// Package runner es el supervisor de ejecuciones.
//
// Por cada tarea crea un git worktree aislado, lanza el agente (Claude Code),
// convierte su salida en eventos persistidos y, al terminar, corre las pruebas
// del proyecto. El usuario solo interviene al final: aprobar, devolver con
// comentarios o descartar.
package runner

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"missioncontrol/internal/claude"
	"missioncontrol/internal/gitx"
	"missioncontrol/internal/procx"
	"missioncontrol/internal/store"
)

// Config con los límites de consumo y concurrencia.
type Config struct {
	MaxConcurrent int           // ejecuciones simultáneas permitidas
	MaxTurns      int           // tope de turnos del agente por ejecución
	TestTimeout   time.Duration // tiempo máximo del comando de pruebas
	Model         string        // modelo de Claude ("" = el del CLI)
}

// Emitter publica cambios hacia la interfaz.
type Emitter interface {
	Event(e store.Event)
	Changed(projectID, taskID, runID string)
}

type active struct {
	mu       sync.Mutex
	cancel   context.CancelFunc
	kill     func()
	canceled bool
}

type Runner struct {
	st      *store.Store
	emit    Emitter
	cfg     Config
	wtRoot  string
	mu      sync.Mutex
	running map[string]*active
	slots   int // reservas ocupadas (incluye ejecuciones en curso)
}

func New(st *store.Store, emit Emitter, dataDir string, cfg Config) *Runner {
	if cfg.MaxConcurrent <= 0 {
		cfg.MaxConcurrent = 2
	}
	if cfg.MaxTurns <= 0 {
		cfg.MaxTurns = 40
	}
	if cfg.TestTimeout <= 0 {
		cfg.TestTimeout = 10 * time.Minute
	}
	return &Runner{st: st, emit: emit, cfg: cfg, wtRoot: filepath.Join(dataDir, "wt"), running: map[string]*active{}}
}

// Recover marca como interrumpidas las ejecuciones que quedaron activas
// cuando la app se cerró.
func (r *Runner) Recover() error {
	runs, err := r.st.ActiveRuns()
	if err != nil {
		return err
	}
	for _, run := range runs {
		run.Status = store.RunInterrupted
		run.Error = "la aplicación se cerró durante la ejecución"
		run.FinishedAt = time.Now().UTC().Format(time.RFC3339Nano)
		r.st.SaveRun(run)
		r.st.SetTaskStatus(run.TaskID, store.TaskFailed)
		r.st.AppendEvent(run, "run.interrupted", "Ejecución interrumpida al cerrar la aplicación", nil)
	}
	return nil
}

// Shutdown detiene todas las ejecuciones activas.
func (r *Runner) Shutdown() {
	r.mu.Lock()
	ids := make([]string, 0, len(r.running))
	for id := range r.running {
		ids = append(ids, id)
	}
	r.mu.Unlock()
	for _, id := range ids {
		r.Cancel(id)
	}
}

// ActiveCount devuelve cuántas ejecuciones hay en curso.
func (r *Runner) ActiveCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.running)
}

// StartTask lanza una ejecución nueva (worktree limpio) para la tarea.
func (r *Runner) StartTask(taskID string) (store.Run, error) {
	ctx := context.Background()
	task, err := r.st.GetTask(taskID)
	if err != nil {
		return store.Run{}, err
	}
	if task.Status == store.TaskRunning || task.Status == store.TaskReview || task.Status == store.TaskCompleted {
		return store.Run{}, fmt.Errorf("la tarea está en estado %q y no se puede iniciar", task.Status)
	}
	proj, err := r.st.GetProject(task.ProjectID)
	if err != nil {
		return store.Run{}, err
	}
	if err := r.reserve(); err != nil {
		return store.Run{}, err
	}
	release := true
	defer func() {
		if release {
			r.release("")
		}
	}()

	// Limpia el worktree de un intento anterior que no se integró.
	if prev, _ := r.st.ListRuns(taskID); len(prev) > 0 {
		r.cleanupWorktree(ctx, proj, prev[0])
	}

	base, err := gitx.RevParse(ctx, proj.RepoPath, proj.BaseBranch)
	if err != nil {
		return store.Run{}, err
	}
	attempt, _ := r.st.MaxAttempt(taskID)
	attempt++
	short := strings.ReplaceAll(store.NewID(), "-", "")[:8]
	run := store.Run{
		TaskID: taskID, ProjectID: proj.ID, Attempt: attempt,
		Status: store.RunRunning, Stage: store.StageImplement,
		Branch:       "mc/" + short,
		WorktreePath: filepath.Join(r.wtRoot, short),
		BaseCommit:   base,
	}
	if err := os.MkdirAll(r.wtRoot, 0o755); err != nil {
		return store.Run{}, err
	}
	if err := gitx.AddWorktree(ctx, proj.RepoPath, run.WorktreePath, run.Branch, base); err != nil {
		return store.Run{}, err
	}
	if err := r.st.CreateRun(&run); err != nil {
		gitx.RemoveWorktree(ctx, proj.RepoPath, run.WorktreePath, run.Branch, true)
		return store.Run{}, err
	}
	r.st.SetTaskStatus(taskID, store.TaskRunning)
	r.event(run, "run.started", fmt.Sprintf("Intento %d · worktree %s creado desde %s", attempt, run.Branch, proj.BaseBranch),
		map[string]any{"branch": run.Branch, "worktree": run.WorktreePath, "baseCommit": base})

	release = false
	go r.execute(run, proj, buildPrompt(task, ""), "")
	return run, nil
}

// ReturnRun devuelve la entrega al agente con comentarios. Continúa la misma
// sesión y el mismo worktree.
func (r *Runner) ReturnRun(runID, feedback string) (store.Run, error) {
	feedback = strings.TrimSpace(feedback)
	if feedback == "" {
		return store.Run{}, errors.New("escribe qué debe corregir el agente")
	}
	prev, err := r.st.GetRun(runID)
	if err != nil {
		return store.Run{}, err
	}
	if prev.Status != store.RunReview {
		return store.Run{}, fmt.Errorf("solo se puede devolver una entrega en revisión")
	}
	proj, err := r.st.GetProject(prev.ProjectID)
	if err != nil {
		return store.Run{}, err
	}
	if err := r.reserve(); err != nil {
		return store.Run{}, err
	}
	prev.Status = store.RunReturned
	r.st.SaveRun(prev)
	r.event(prev, "run.returned", "Devuelta con comentarios: "+clip(feedback, 200), map[string]any{"feedback": feedback})

	run := prev
	run.Attempt = prev.Attempt + 1
	run.Status, run.Stage = store.RunRunning, store.StageImplement
	run.Feedback, run.Error, run.DiffStat, run.FinishedAt = feedback, "", "", ""
	run.CostUSD, run.Turns = 0, 0
	if err := r.st.CreateRun(&run); err != nil {
		r.release("")
		return store.Run{}, err
	}
	r.st.SetTaskStatus(run.TaskID, store.TaskRunning)
	r.event(run, "run.started", fmt.Sprintf("Intento %d · continúa en %s con los comentarios", run.Attempt, run.Branch), nil)
	go r.execute(run, proj, feedbackPrompt(feedback), prev.SessionID)
	return run, nil
}

// Cancel detiene una ejecución en curso (agente o pruebas).
func (r *Runner) Cancel(runID string) error {
	r.mu.Lock()
	a := r.running[runID]
	r.mu.Unlock()
	if a == nil {
		return errors.New("la ejecución no está en curso")
	}
	a.mu.Lock()
	a.canceled = true
	if a.kill != nil {
		a.kill()
	}
	a.mu.Unlock()
	a.cancel()
	return nil
}

// Approve confirma los cambios, los fusiona en la rama base y limpia el worktree.
func (r *Runner) Approve(runID string) error {
	ctx := context.Background()
	run, err := r.st.GetRun(runID)
	if err != nil {
		return err
	}
	if run.Status != store.RunReview {
		return errors.New("solo se puede aprobar una entrega en revisión")
	}
	task, _ := r.st.GetTask(run.TaskID)
	proj, err := r.st.GetProject(run.ProjectID)
	if err != nil {
		return err
	}
	msg := "Mission Control: " + task.Title
	if err := gitx.CommitAll(ctx, run.WorktreePath, msg); err != nil {
		return fmt.Errorf("no se pudo confirmar el trabajo del agente: %w", err)
	}
	if err := gitx.Merge(ctx, proj.RepoPath, proj.BaseBranch, run.Branch, msg); err != nil {
		return err
	}
	gitx.RemoveWorktree(ctx, proj.RepoPath, run.WorktreePath, run.Branch, true)
	run.Status, run.Stage = store.RunApproved, store.StageDone
	r.st.SaveRun(run)
	r.st.SetTaskStatus(run.TaskID, store.TaskCompleted)
	r.event(run, "run.approved", "Entrega aprobada y fusionada en "+proj.BaseBranch, nil)
	return nil
}

// Discard descarta el trabajo del intento y devuelve la tarea a pendiente.
func (r *Runner) Discard(runID string) error {
	ctx := context.Background()
	run, err := r.st.GetRun(runID)
	if err != nil {
		return err
	}
	switch run.Status {
	case store.RunReview, store.RunFailed, store.RunCanceled, store.RunInterrupted:
	default:
		return fmt.Errorf("no se puede descartar una ejecución en estado %q", run.Status)
	}
	proj, err := r.st.GetProject(run.ProjectID)
	if err != nil {
		return err
	}
	gitx.RemoveWorktree(ctx, proj.RepoPath, run.WorktreePath, run.Branch, true)
	run.Status = store.RunDiscarded
	r.st.SaveRun(run)
	r.st.SetTaskStatus(run.TaskID, store.TaskPending)
	r.event(run, "run.discarded", "Cambios descartados; la tarea vuelve a pendiente", nil)
	return nil
}

// Diff devuelve el diff de la ejecución contra su commit base.
func (r *Runner) Diff(runID string) (string, error) {
	run, err := r.st.GetRun(runID)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(run.WorktreePath); err != nil {
		return "", errors.New("el worktree de esta ejecución ya no existe")
	}
	return gitx.Diff(context.Background(), run.WorktreePath, run.BaseCommit)
}

// ---------- ejecución ----------

func (r *Runner) execute(run store.Run, proj store.Project, prompt, resume string) {
	ctx, cancel := context.WithCancel(context.Background())
	a := &active{cancel: cancel}
	r.mu.Lock()
	r.running[run.ID] = a
	r.mu.Unlock()
	defer func() {
		cancel()
		r.release(run.ID)
		r.emit.Changed(run.ProjectID, run.TaskID, run.ID)
	}()

	res, err := r.runAgent(ctx, a, &run, prompt, resume)
	if res != nil {
		run.SessionID, run.CostUSD, run.Turns = res.SessionID, res.CostUSD, res.Turns
	}
	if a.wasCanceled() {
		r.finish(run, store.RunCanceled, store.TaskFailed, "cancelada por el usuario", "run.canceled", "Ejecución cancelada")
		return
	}
	if err != nil || res == nil || res.IsError {
		msg := "el agente no terminó correctamente"
		if err != nil {
			msg = err.Error()
		} else if res != nil && res.Text != "" {
			msg = clip(res.Text, 300)
		}
		r.finish(run, store.RunFailed, store.TaskFailed, msg, "run.failed", "Falló la implementación: "+msg)
		return
	}

	stat, _ := gitx.DiffStat(ctx, run.WorktreePath, run.BaseCommit)
	run.DiffStat = stat
	if strings.TrimSpace(stat) == "" {
		r.event(run, "diff.empty", "El agente no modificó archivos", nil)
	}

	if strings.TrimSpace(proj.TestCommand) != "" {
		run.Stage, run.Status = store.StageTest, store.RunTesting
		r.save(run)
		ok := r.runTests(ctx, a, run, proj.TestCommand)
		if a.wasCanceled() {
			r.finish(run, store.RunCanceled, store.TaskFailed, "cancelada por el usuario", "run.canceled", "Ejecución cancelada")
			return
		}
		if !ok {
			r.finish(run, store.RunFailed, store.TaskFailed, "las pruebas fallaron", "run.failed", "Fallaron las pruebas")
			return
		}
	} else {
		r.event(run, "test.skipped", "Sin comando de pruebas configurado; se omite la verificación", nil)
	}

	run.Stage, run.Status = store.StageReview, store.RunReview
	run.FinishedAt = time.Now().UTC().Format(time.RFC3339Nano)
	r.save(run)
	r.st.SetTaskStatus(run.TaskID, store.TaskReview)
	r.event(run, "run.review", "Lista para revisión humana", map[string]any{"diffStat": stat})
}

func (r *Runner) runAgent(ctx context.Context, a *active, run *store.Run, prompt, resume string) (*claude.Result, error) {
	args := claude.Args(claude.Options{ResumeSession: resume, MaxTurns: r.cfg.MaxTurns, Model: r.cfg.Model})
	cmd := procx.Command(ctx, run.WorktreePath, "claude", args...)
	cmd.Stdin = strings.NewReader(prompt)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	var stderr strings.Builder
	cmd.Stderr = &limitWriter{w: &stderr, n: 8000}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("no se pudo iniciar Claude Code (¿está instalado y en el PATH?): %w", err)
	}
	a.setKill(func() { procx.KillTree(cmd) })

	var result *claude.Result
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	for sc.Scan() {
		evs, res, perr := claude.Parse(sc.Bytes())
		if perr != nil {
			continue // línea no JSON: se ignora
		}
		for _, e := range evs {
			if e.Type == "agent.started" {
				if sid, _ := e.Payload["sessionId"].(string); sid != "" && run.SessionID == "" {
					run.SessionID = sid
					r.save(*run)
				}
			}
			r.event(*run, e.Type, e.Summary, e.Payload)
		}
		if res != nil {
			result = res
		}
	}
	werr := cmd.Wait()
	a.setKill(nil)
	if result == nil && werr != nil && !a.wasCanceled() {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = werr.Error()
		}
		return nil, errors.New(clip(msg, 500))
	}
	return result, nil
}

func (r *Runner) runTests(ctx context.Context, a *active, run store.Run, line string) bool {
	r.event(run, "test.started", "Ejecutando pruebas: "+line, map[string]any{"command": line})
	tctx, cancel := context.WithTimeout(ctx, r.cfg.TestTimeout)
	defer cancel()
	cmd := procx.Shell(tctx, run.WorktreePath, line)
	var buf tailBuffer
	buf.max = 12000
	cmd.Stdout, cmd.Stderr = &buf, &buf
	start := time.Now()
	if err := cmd.Start(); err != nil {
		r.event(run, "test.finished", "No se pudo ejecutar el comando de pruebas", map[string]any{"ok": false, "output": err.Error()})
		return false
	}
	a.setKill(func() { procx.KillTree(cmd) })
	err := cmd.Wait()
	a.setKill(nil)
	out := buf.String()
	ok := err == nil
	code := 0
	if cmd.ProcessState != nil {
		code = cmd.ProcessState.ExitCode()
	}
	sum := fmt.Sprintf("Pruebas aprobadas (%s)", time.Since(start).Round(time.Second))
	if !ok {
		sum = fmt.Sprintf("Pruebas fallidas · código %d", code)
		if tctx.Err() == context.DeadlineExceeded {
			sum = "Pruebas canceladas por tiempo límite"
		}
	}
	r.event(run, "test.finished", sum, map[string]any{"ok": ok, "exitCode": code, "output": out})
	return ok
}

// ---------- utilidades ----------

func (r *Runner) reserve() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.slots >= r.cfg.MaxConcurrent {
		return fmt.Errorf("límite de %d ejecuciones simultáneas alcanzado", r.cfg.MaxConcurrent)
	}
	r.slots++
	return nil
}

// release libera la reserva. Con runID vacío solo descuenta una reserva pendiente.
func (r *Runner) release(runID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if runID != "" {
		delete(r.running, runID)
	}
	if r.slots > 0 {
		r.slots--
	}
}

func (r *Runner) cleanupWorktree(ctx context.Context, proj store.Project, prev store.Run) {
	if prev.WorktreePath == "" || prev.Status == store.RunApproved || prev.Status == store.RunDiscarded {
		return
	}
	if _, err := os.Stat(prev.WorktreePath); err == nil {
		gitx.RemoveWorktree(ctx, proj.RepoPath, prev.WorktreePath, prev.Branch, true)
	}
}

func (r *Runner) finish(run store.Run, status, taskStatus, errMsg, evType, summary string) {
	run.Status, run.Error = status, errMsg
	run.FinishedAt = time.Now().UTC().Format(time.RFC3339Nano)
	r.save(run)
	r.st.SetTaskStatus(run.TaskID, taskStatus)
	r.event(run, evType, summary, map[string]any{"error": errMsg})
}

func (r *Runner) save(run store.Run) {
	r.st.SaveRun(run)
	r.emit.Changed(run.ProjectID, run.TaskID, run.ID)
}

// event persiste primero y luego publica a la interfaz.
func (r *Runner) event(run store.Run, typ, summary string, payload any) {
	e, err := r.st.AppendEvent(run, typ, summary, payload)
	if err != nil {
		return
	}
	r.emit.Event(e)
}

func (a *active) setKill(f func()) {
	a.mu.Lock()
	a.kill = f
	a.mu.Unlock()
}

func (a *active) wasCanceled() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.canceled
}

func buildPrompt(t store.Task, _ string) string {
	var b strings.Builder
	b.WriteString("Eres un agente de desarrollo trabajando en un git worktree aislado de este repositorio.\n")
	b.WriteString("Reglas: trabaja solo dentro de esta carpeta; no hagas commits ni cambies de rama; ")
	b.WriteString("si el proyecto tiene pruebas, ejecútalas antes de terminar. ")
	b.WriteString("Al final, resume en pocas líneas qué cambiaste y cómo verificarlo.\n\n")
	b.WriteString("## Tarea\n" + t.Title + "\n")
	if s := strings.TrimSpace(t.Goal); s != "" {
		b.WriteString("\n## Objetivo\n" + s + "\n")
	}
	if s := strings.TrimSpace(t.Acceptance); s != "" {
		b.WriteString("\n## Criterios de aceptación\n" + s + "\n")
	}
	return b.String()
}

func feedbackPrompt(feedback string) string {
	return "La revisión humana devolvió tu entrega. Corrige lo siguiente en el mismo worktree, " +
		"sin hacer commits, y vuelve a resumir los cambios:\n\n" + feedback
}

func clip(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n]) + "…"
}

type limitWriter struct {
	w io.Writer
	n int
}

func (l *limitWriter) Write(p []byte) (int, error) {
	if l.n <= 0 {
		return len(p), nil
	}
	q := p
	if len(q) > l.n {
		q = q[:l.n]
	}
	l.n -= len(q)
	l.w.Write(q)
	return len(p), nil
}

// tailBuffer conserva solo los últimos max bytes (la cola de la salida de pruebas).
type tailBuffer struct {
	mu  sync.Mutex
	b   []byte
	max int
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, p...)
	if len(t.b) > t.max {
		t.b = t.b[len(t.b)-t.max:]
	}
	return len(p), nil
}

func (t *tailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.b)
}
