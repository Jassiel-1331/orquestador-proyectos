// Package runner es el supervisor de ejecuciones: coordina al equipo de agentes.
//
// Cada tarea recorre un flujo con roles reales:
//
//	planificador → programador → pruebas → revisor → humano
//
// El programador trabaja en un git worktree aislado. Si las pruebas fallan o el
// revisor pide cambios, el trabajo vuelve al programador (misma sesión) con el
// motivo, hasta un máximo de correcciones automáticas. Cada intervención queda
// como un paso persistido y cada acción de los agentes como un evento.
package runner

import (
	"bufio"
	"context"
	"encoding/json"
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
	MaxTurns      int           // tope de turnos del programador por paso
	TestTimeout   time.Duration // tiempo máximo del comando de pruebas
	Model         string        // modelo de Claude por defecto ("" = el del CLI)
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

// ---------- detalle de los pasos ----------

// Detail es lo que cada paso guarda además de sus eventos.
type Detail struct {
	Reason   string   `json:"reason,omitempty"`   // por qué empezó este paso (motivo de la corrección)
	From     string   `json:"from,omitempty"`     // rol que devolvió el trabajo
	Result   string   `json:"result,omitempty"`   // respuesta final del agente
	Plan     *Plan    `json:"plan,omitempty"`     // salida del planificador
	Review   *Review  `json:"review,omitempty"`   // veredicto del revisor
	Command  string   `json:"command,omitempty"`  // comando de pruebas
	ExitCode *int     `json:"exitCode,omitempty"` // código de salida de las pruebas
	Output   string   `json:"output,omitempty"`   // cola de la salida de las pruebas
	Files    []string `json:"files,omitempty"`    // archivos cambiados respecto a la base
	DiffStat string   `json:"diffStat,omitempty"`
	Merge    *Merge   `json:"merge,omitempty"` // resultado final al aprobar
	Error    string   `json:"error,omitempty"`
	Note     string   `json:"note,omitempty"`
	Denied   []string `json:"denied,omitempty"` // acciones que Claude Code le negó al agente por falta de permiso
}

// Merge describe lo que quedó en el repositorio al aprobar una entrega.
type Merge struct {
	Repo    string          `json:"repo"`    // carpeta del repositorio
	Branch  string          `json:"branch"`  // rama base donde se fusionó
	Commit  string          `json:"commit"`  // commit de fusión
	Work    string          `json:"work"`    // commit con el trabajo del equipo
	Files   []gitx.FileStat `json:"files"`   // archivos cambiados
	Added   int             `json:"added"`   // líneas añadidas en total
	Deleted int             `json:"deleted"` // líneas quitadas en total
}

type Plan struct {
	Resumen  string   `json:"resumen"`
	Pasos    []string `json:"pasos"`
	Archivos []string `json:"archivos"`
	Riesgos  []string `json:"riesgos"`
	Skills   []PlanSkill `json:"skills,omitempty"` // skills que el programador debe seguir
}

type Review struct {
	Veredicto string    `json:"veredicto"` // aprobado | cambios
	Resumen   string    `json:"resumen"`
	Hallazgos []Finding `json:"hallazgos"`
}

type Finding struct {
	Severidad string `json:"severidad"`
	Detalle   string `json:"detalle"`
}

const planSchema = `{"type":"object","properties":{"resumen":{"type":"string","description":"Enfoque en 1-2 frases"},"pasos":{"type":"array","items":{"type":"string"},"description":"3 a 6 pasos concretos"},"archivos":{"type":"array","items":{"type":"string"},"description":"Archivos que probablemente cambien"},"riesgos":{"type":"array","items":{"type":"string"}},"skills":{"type":"array","description":"Skills que el programador debe seguir (máximo 3; vacío si ninguna aporta)","items":{"type":"object","properties":{"nombre":{"type":"string"},"motivo":{"type":"string"}},"required":["nombre","motivo"]}}},"required":["resumen","pasos","archivos","riesgos"]}`

const reviewSchema = `{"type":"object","properties":{"veredicto":{"type":"string","enum":["aprobado","cambios"]},"resumen":{"type":"string","description":"Conclusión en 1-2 frases"},"hallazgos":{"type":"array","items":{"type":"object","properties":{"severidad":{"type":"string","enum":["alta","media","baja"]},"detalle":{"type":"string"}},"required":["severidad","detalle"]}}},"required":["veredicto","resumen","hallazgos"]}`

// step es un paso en curso con su detalle decodificado.
type step struct {
	store.Step
	d      Detail
	skills []string // skills que el agente tenía disponibles (según el CLI al iniciar)
}

func (r *Runner) newStep(run *store.Run, role, title string, iteration int, d Detail) *step {
	s := &step{Step: store.Step{RunID: run.ID, Role: role, Iteration: iteration, Status: store.StepRunning, Title: title}, d: d}
	s.Detail, _ = json.Marshal(s.d)
	if err := r.st.CreateStep(&s.Step); err != nil {
		return s
	}
	run.Stage = role
	r.st.SaveRun(*run)
	r.emit.Changed(run.ProjectID, run.TaskID, run.ID)
	return s
}

func (r *Runner) closeStep(run store.Run, s *step, status, summary string) {
	s.Status, s.Summary = status, summary
	if status != store.StepWaiting {
		s.FinishedAt = store.Now()
	}
	s.Detail, _ = json.Marshal(s.d)
	r.st.SaveStep(s.Step)
	r.emit.Changed(run.ProjectID, run.TaskID, run.ID)
}

// ---------- ciclo de vida ----------

// Recover marca como interrumpidas las ejecuciones que quedaron activas
// cuando la app se cerró.
func (r *Runner) Recover() error {
	runs, err := r.st.ActiveRuns()
	if err != nil {
		return err
	}
	for _, run := range runs {
		steps, _ := r.st.OpenSteps(run.ID)
		for _, s := range steps {
			s.Status, s.FinishedAt = store.StepInterrupted, store.Now()
			s.Summary = "Interrumpido al cerrar la aplicación"
			r.st.SaveStep(s)
		}
		run.Status = store.RunInterrupted
		run.Error = "la aplicación se cerró durante la ejecución"
		run.FinishedAt = store.Now()
		r.st.SaveRun(run)
		r.st.SetTaskStatus(run.TaskID, store.TaskFailed)
		r.st.AppendEvent(run, "", "run.interrupted", "Ejecución interrumpida al cerrar la aplicación", nil)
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

// StartTask lanza el equipo sobre la tarea, en un worktree limpio.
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
		Status: store.RunRunning, Stage: store.RoleImplement,
		Branch:       "mc/" + short,
		WorktreePath: filepath.Join(r.wtRoot, short),
		BaseCommit:   base,
	}
	if proj.UsePlanner {
		run.Stage = store.RolePlan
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
	r.event(run, "", "run.started", fmt.Sprintf("Intento %d · worktree %s creado desde %s", attempt, run.Branch, proj.BaseBranch),
		map[string]any{"branch": run.Branch, "worktree": run.WorktreePath, "baseCommit": base})

	release = false
	go r.pipeline(run, proj, task, job{fresh: true})
	return run, nil
}

// ReturnRun devuelve la entrega al programador con los comentarios del humano.
// Continúa la misma ejecución, la misma sesión y el mismo worktree.
func (r *Runner) ReturnRun(runID, feedback string) (store.Run, error) {
	feedback = strings.TrimSpace(feedback)
	if feedback == "" {
		return store.Run{}, errors.New("escribe qué debe corregir el equipo")
	}
	run, err := r.st.GetRun(runID)
	if err != nil {
		return store.Run{}, err
	}
	if run.Status != store.RunReview {
		return store.Run{}, errors.New("solo se puede devolver una entrega en revisión")
	}
	proj, err := r.st.GetProject(run.ProjectID)
	if err != nil {
		return store.Run{}, err
	}
	task, err := r.st.GetTask(run.TaskID)
	if err != nil {
		return store.Run{}, err
	}
	if err := r.reserve(); err != nil {
		return store.Run{}, err
	}
	r.closeHuman(run, store.StepReturned, "Devuelto con comentarios")
	// Las indicaciones humanas se acumulan: el revisor las necesita todas para no
	// tratar como "fuera de alcance" lo que la persona pidió después.
	if run.Feedback != "" {
		run.Feedback += "\n---\n"
	}
	run.Status, run.Feedback, run.Error, run.FinishedAt = store.RunRunning, run.Feedback+feedback, "", ""
	r.st.SaveRun(run)
	r.st.SetTaskStatus(run.TaskID, store.TaskRunning)
	r.event(run, "", "run.returned", "Devuelto por ti: "+clip(feedback, 200), map[string]any{"feedback": feedback})
	go r.pipeline(run, proj, task, job{reason: feedback, from: store.RoleHuman})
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
	// El trabajo lo firma el agente; la fusión, la persona que aprueba (ver commits.go).
	if err := gitx.CommitAllAs(ctx, run.WorktreePath, gitx.AgentIdentity, agentCommitMessage(task, run, proj)); err != nil {
		return fmt.Errorf("no se pudo confirmar el trabajo del equipo: %w", err)
	}
	// Lo que entra en el repositorio, antes de que desaparezca el worktree.
	m := &Merge{Repo: proj.RepoPath, Branch: proj.BaseBranch}
	m.Work, _ = gitx.RevParse(ctx, run.WorktreePath, "HEAD")
	m.Files, _ = gitx.FileStats(ctx, run.WorktreePath, run.BaseCommit, "HEAD")
	for _, f := range m.Files {
		m.Added += f.Added
		m.Deleted += f.Deleted
	}
	msg := mergeMessage(task, run, gitx.UserName(ctx, proj.RepoPath))
	if err := gitx.Merge(ctx, proj.RepoPath, proj.BaseBranch, run.Branch, msg); err != nil {
		return err
	}
	m.Commit, _ = gitx.RevParse(ctx, proj.RepoPath, "HEAD")
	gitx.RemoveWorktree(ctx, proj.RepoPath, run.WorktreePath, run.Branch, true)
	r.closeHuman(run, store.StepOK, "Aprobado y fusionado en "+proj.BaseBranch, m)
	run.Status, run.Stage, run.FinishedAt = store.RunApproved, store.RoleHuman, store.Now()
	run.MergeCommit = m.Commit
	r.st.SaveRun(run)
	r.st.SetTaskStatus(run.TaskID, store.TaskCompleted)
	r.event(run, "", "run.approved", "Entrega aprobada y fusionada en "+proj.BaseBranch, nil)
	r.emit.Changed(run.ProjectID, run.TaskID, run.ID)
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
	r.closeHuman(run, store.StepCanceled, "Descartado")
	run.Status = store.RunDiscarded
	r.st.SaveRun(run)
	r.st.SetTaskStatus(run.TaskID, store.TaskPending)
	r.event(run, "", "run.discarded", "Cambios descartados; la tarea vuelve a pendiente", nil)
	r.emit.Changed(run.ProjectID, run.TaskID, run.ID)
	return nil
}

func (r *Runner) closeHuman(run store.Run, status, summary string, merge ...*Merge) {
	steps, _ := r.st.OpenSteps(run.ID)
	for _, s := range steps {
		if s.Role == store.RoleHuman {
			s.Status, s.Summary, s.FinishedAt = status, summary, store.Now()
			if len(merge) > 0 && merge[0] != nil {
				var d Detail
				json.Unmarshal(s.Detail, &d)
				d.Merge = merge[0]
				s.Detail, _ = json.Marshal(d)
			}
			r.st.SaveStep(s)
		}
	}
}

// Diff devuelve el diff de la ejecución contra su commit base.
func (r *Runner) Diff(runID string) (string, error) {
	run, err := r.st.GetRun(runID)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(run.WorktreePath); err != nil {
		// Ya fusionada: el trabajo del equipo es el segundo padre del commit de fusión.
		if run.Status == store.RunApproved {
			if proj, err := r.st.GetProject(run.ProjectID); err == nil {
				ctx := context.Background()
				merge := run.MergeCommit
				if merge == "" {
					// Aprobada con una versión anterior: se busca la fusión por su mensaje.
					task, _ := r.st.GetTask(run.TaskID)
					merge, _ = gitx.FindMerge(ctx, proj.RepoPath, mergeSubject(task))
					if merge == "" {
						merge, _ = gitx.FindMerge(ctx, proj.RepoPath, legacyMergeSubject(task))
					}
				}
				if merge != "" {
					return gitx.DiffRange(ctx, proj.RepoPath, run.BaseCommit, merge+"^2")
				}
			}
		}
		return "", errors.New("los cambios de este intento ya no están disponibles (se descartaron o son de una versión anterior)")
	}
	return gitx.Diff(context.Background(), run.WorktreePath, run.BaseCommit)
}

// ---------- el flujo del equipo ----------

type job struct {
	fresh  bool   // primera vuelta: incluye al planificador
	reason string // motivo de la corrección cuando el trabajo vuelve al programador
	from   string // rol que lo devolvió
}

func (r *Runner) pipeline(run store.Run, proj store.Project, task store.Task, j job) {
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

	model := proj.Model
	if model == "" {
		model = r.cfg.Model
	}

	ts := skillsFor(proj, task)
	var plan *Plan
	if j.fresh && proj.UsePlanner {
		plan = r.planStep(ctx, a, &run, task, model, ts)
		if a.wasCanceled() {
			r.cancelRun(run)
			return
		}
	} else if !j.fresh && !ts.off {
		// Tras una devolución se reanuda la sesión: las skills del plan siguen vigentes.
		if p := r.lastPlan(run.ID); p != nil {
			ts.chosen = p.Skills
		}
	}
	if plan != nil {
		ts.chosen = plan.Skills
	}
	if err := ts.prepare(filepath.Join(filepath.Dir(r.wtRoot), "skills", run.ID)); err != nil {
		r.event(run, "", "skills.error", "No se pudieron cargar las skills del catálogo: "+clip(err.Error(), 160), nil)
	}
	defer ts.cleanup()

	reason, from := j.reason, j.from
	fixes := 0
	note := ""
	web := proj.AllowWeb
	for {
		iter := r.countRole(run.ID, store.RoleImplement) + 1
		ok, denied := r.implementStep(ctx, a, &run, task, plan, reason, from, iter, model, ts, web)
		if !ok {
			if a.wasCanceled() {
				r.cancelRun(run)
			} else {
				r.failRun(run, "el programador no pudo completar el trabajo")
			}
			return
		}

		if strings.TrimSpace(proj.TestCommand) != "" {
			ok, s := r.testStep(ctx, a, &run, proj.TestCommand, iter)
			if a.wasCanceled() {
				r.cancelRun(run)
				return
			}
			if !ok && len(denied) > 0 {
				// Sin permiso, otra corrección automática no cambiaría nada (RN-09).
				r.closeStep(run, s, store.StepWarn, "Fallan las pruebas y al programador le faltan permisos; decide tú")
				note = deniedNote(denied, web)
				break
			}
			if !ok {
				if fixes < proj.MaxFixes {
					fixes++
					r.closeStep(run, s, store.StepReturned, "Fallaron las pruebas · devuelto al programador")
					r.event(run, s.ID, "handoff.returned", "Pruebas → programador: hay pruebas que fallan", nil)
					reason, from = "Las pruebas del proyecto fallaron. Salida (últimas líneas):\n\n"+tail(s.d.Output, 4000), store.RoleTest
					continue
				}
				r.closeStep(run, s, store.StepFailed, fmt.Sprintf("Las pruebas siguen fallando tras %d correcciones", fixes))
				r.failRun(run, "las pruebas siguen fallando")
				return
			}
			r.closeStep(run, s, store.StepOK, "Pruebas aprobadas")
		}

		if proj.UseReviewer {
			rev, s := r.reviewStep(ctx, a, &run, task, model, ts)
			if a.wasCanceled() {
				r.cancelRun(run)
				return
			}
			if rev != nil && rev.Veredicto == "cambios" && len(denied) > 0 {
				// Sin permiso, otra corrección automática no cambiaría nada (RN-09).
				r.closeStep(run, s, store.StepWarn, "Pide cambios, pero al programador le faltan permisos; decide tú")
				note = deniedNote(denied, web)
			} else if rev != nil && rev.Veredicto == "cambios" {
				if fixes < proj.MaxFixes {
					fixes++
					r.closeStep(run, s, store.StepReturned, "Pide cambios · devuelto al programador")
					r.event(run, s.ID, "handoff.returned", "Revisor → programador: "+clip(rev.Resumen, 160), nil)
					reason, from = "El revisor pidió cambios:\n\n"+formatFindings(rev), store.RoleReview
					continue
				}
				r.closeStep(run, s, store.StepWarn, "Sigue pidiendo cambios; decide tú")
				note = fmt.Sprintf("El revisor aún pide cambios tras %d correcciones automáticas.", fixes)
			} else if rev != nil {
				r.closeStep(run, s, store.StepOK, "Aprobado por el revisor")
			} else {
				r.closeStep(run, s, store.StepWarn, "No se obtuvo un veredicto claro")
				note = "El revisor no entregó un veredicto; revisa con más atención."
			}
		}
		if len(denied) > 0 && note == "" {
			note = deniedNote(denied, web)
		}
		break
	}

	// Compuerta humana.
	stat, _ := gitx.DiffStat(ctx, run.WorktreePath, run.BaseCommit)
	run.DiffStat = stat
	h := r.newStep(&run, store.RoleHuman, "Tu revisión", 0, Detail{Note: note, DiffStat: stat})
	r.closeStep(run, h, store.StepWaiting, "Esperando tu decisión")
	run.Status, run.Stage, run.FinishedAt = store.RunReview, store.RoleHuman, store.Now()
	r.st.SaveRun(run)
	r.st.SetTaskStatus(run.TaskID, store.TaskReview)
	r.event(run, h.ID, "run.review", "Lista para tu revisión", map[string]any{"diffStat": stat})
}

func (r *Runner) planStep(ctx context.Context, a *active, run *store.Run, task store.Task, model string, ts *teamSkills) *Plan {
	s := r.newStep(run, store.RolePlan, "Plan", 1, Detail{})
	r.event(*run, s.ID, "handoff", "Tarea → planificador", nil)
	res, err := r.runClaude(ctx, a, run, s, planPrompt(task, !ts.off, ts.catalog), claude.Options{MaxTurns: 14, Model: model, ReadOnly: true, JSONSchema: planSchema, AddDirs: refDirs(task), NoSkills: ts.off})
	r.addCost(run, s, res)
	if a.wasCanceled() {
		r.closeStep(*run, s, store.StepCanceled, "Cancelado")
		return nil
	}
	var p Plan
	if err != nil || res == nil || res.Structured == nil || json.Unmarshal(res.Structured, &p) != nil {
		s.d.Error = errText(err, res)
		r.closeStep(*run, s, store.StepWarn, "Sin plan; el programador planificará por su cuenta")
		return nil
	}
	// Solo valen las skills que existen: instaladas (según el CLI) o del catálogo ofrecido.
	if ts.off {
		p.Skills = nil
	} else {
		p.Skills = ts.resolve(p.Skills, s.skills)
	}
	if len(p.Skills) > 0 {
		names := make([]string, len(p.Skills))
		for i, k := range p.Skills {
			names[i] = k.Nombre
		}
		r.event(*run, s.ID, "skills.selected", "Skills para el programador: "+strings.Join(names, ", "), map[string]any{"skills": p.Skills})
	}
	s.d.Plan = &p
	r.closeStep(*run, s, store.StepOK, p.Resumen)
	return &p
}

func (r *Runner) implementStep(ctx context.Context, a *active, run *store.Run, task store.Task, plan *Plan, reason, from string, iter int, model string, ts *teamSkills, web bool) (bool, []string) {
	title := "Implementación"
	if iter > 1 {
		title = fmt.Sprintf("Corrección %d", iter-1)
	}
	s := r.newStep(run, store.RoleImplement, title, iter, Detail{Reason: reason, From: from})
	switch {
	case from != "":
		r.event(*run, s.ID, "handoff", roleName(from)+" → programador", nil)
	case plan != nil:
		r.event(*run, s.ID, "handoff", "Planificador → programador", nil)
	default:
		r.event(*run, s.ID, "handoff", "Tarea → programador", nil)
	}
	skillsBlock := ""
	if !ts.off {
		skillsBlock = skillsWorkBlock(ts.chosen, ts.invoke)
	}
	prompt := implementPrompt(task, plan, skillsBlock)
	resume := ""
	if reason != "" && run.SessionID != "" {
		prompt, resume = fixPrompt(from, reason), run.SessionID
	} else if reason != "" {
		prompt += "\n\n## Corrección pedida\n" + reason
	}
	if len(ts.chosen) > 0 && resume == "" {
		r.event(*run, s.ID, "skills.loaded", "Sigue las skills: "+strings.Join(ts.names(), ", "), map[string]any{"skills": ts.names()})
	}
	opts := claude.Options{MaxTurns: r.cfg.MaxTurns, Model: model, ResumeSession: resume, AddDirs: refDirs(task), PluginDirs: ts.plugins, NoSkills: ts.off}
	if web {
		opts.AllowedTools = claude.WebTools
	}
	res, err := r.runClaude(ctx, a, run, s, prompt, opts)
	r.addCost(run, s, res)
	if res != nil && res.SessionID != "" {
		run.SessionID = res.SessionID
		r.st.SaveRun(*run)
	}
	if a.wasCanceled() {
		r.closeStep(*run, s, store.StepCanceled, "Cancelado")
		return false, nil
	}
	if err != nil || res == nil || res.IsError {
		s.d.Error = errText(err, res)
		r.closeStep(*run, s, store.StepFailed, "Falló: "+clip(s.d.Error, 160))
		return false, nil
	}
	s.d.Result = res.Text
	if len(res.Denied) > 0 {
		s.d.Denied = res.Denied
		r.event(*run, s.ID, "agent.denied", fmt.Sprintf("Sin permiso para %d acción(es): %s", len(res.Denied), clip(strings.Join(res.Denied, " · "), 200)),
			map[string]any{"denied": res.Denied})
	}
	files, _ := gitx.ChangedFiles(ctx, run.WorktreePath, run.BaseCommit)
	s.d.Files = files
	stat, _ := gitx.DiffStat(ctx, run.WorktreePath, run.BaseCommit)
	s.d.DiffStat = stat
	run.DiffStat = stat
	r.st.SaveRun(*run)
	summary := fmt.Sprintf("%d archivo(s) con cambios", len(files))
	if len(files) == 0 {
		summary = "No modificó archivos"
	}
	if len(res.Denied) > 0 {
		summary += " · le faltaron permisos"
	}
	r.closeStep(*run, s, store.StepOK, summary)
	return true, res.Denied
}

func (r *Runner) testStep(ctx context.Context, a *active, runp *store.Run, line string, iter int) (bool, *step) {
	s := r.newStep(runp, store.RoleTest, "Pruebas", iter, Detail{Command: line})
	run := *runp
	r.event(run, s.ID, "handoff", "Programador → pruebas", nil)
	r.event(run, s.ID, "test.started", "Ejecutando: "+line, map[string]any{"command": line})
	tctx, cancel := context.WithTimeout(ctx, r.cfg.TestTimeout)
	defer cancel()
	cmd := procx.Shell(tctx, run.WorktreePath, line)
	var buf tailBuffer
	buf.max = 12000
	cmd.Stdout, cmd.Stderr = &buf, &buf
	start := time.Now()
	if err := cmd.Start(); err != nil {
		s.d.Output = err.Error()
		r.event(run, s.ID, "test.finished", "No se pudo ejecutar el comando de pruebas", map[string]any{"ok": false})
		return false, s
	}
	a.setKill(func() { procx.KillTree(cmd) })
	err := cmd.Wait()
	a.setKill(nil)
	if a.wasCanceled() {
		r.closeStep(run, s, store.StepCanceled, "Cancelado")
		return false, s
	}
	code := 0
	if cmd.ProcessState != nil {
		code = cmd.ProcessState.ExitCode()
	}
	s.d.ExitCode, s.d.Output = &code, buf.String()
	ok := err == nil
	sum := fmt.Sprintf("Pruebas aprobadas en %s", time.Since(start).Round(time.Second))
	if !ok {
		sum = fmt.Sprintf("Pruebas fallidas · código %d", code)
		if tctx.Err() == context.DeadlineExceeded {
			sum = "Pruebas canceladas por tiempo límite"
		}
	}
	r.event(run, s.ID, "test.finished", sum, map[string]any{"ok": ok, "exitCode": code})
	return ok, s
}

func (r *Runner) reviewStep(ctx context.Context, a *active, run *store.Run, task store.Task, model string, ts *teamSkills) (*Review, *step) {
	iter := r.countRole(run.ID, store.RoleReview) + 1
	s := r.newStep(run, store.RoleReview, "Revisión", iter, Detail{})
	r.event(*run, s.ID, "handoff", "Programador → revisor", nil)
	diff, _ := gitx.Diff(ctx, run.WorktreePath, run.BaseCommit)
	res, err := r.runClaude(ctx, a, run, s, reviewPrompt(task, run.Feedback, diff, ts.chosen, ts.invoke), claude.Options{MaxTurns: 14, Model: model, ReadOnly: true, JSONSchema: reviewSchema, AddDirs: refDirs(task), PluginDirs: ts.plugins, NoSkills: ts.off})
	r.addCost(run, s, res)
	if a.wasCanceled() {
		r.closeStep(*run, s, store.StepCanceled, "Cancelado")
		return nil, s
	}
	var rev Review
	if err != nil || res == nil || res.Structured == nil || json.Unmarshal(res.Structured, &rev) != nil {
		s.d.Error = errText(err, res)
		return nil, s
	}
	s.d.Review = &rev
	return &rev, s
}

// runClaude ejecuta Claude Code y convierte su salida en eventos del paso.
func (r *Runner) runClaude(ctx context.Context, a *active, run *store.Run, s *step, prompt string, opts claude.Options) (*claude.Result, error) {
	cmd := procx.Command(ctx, run.WorktreePath, "claude", claude.Args(opts)...)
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
	var stream claude.Stream // recuerda los subagentes para guardar lo que devuelven
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	for sc.Scan() {
		evs, res, perr := stream.Parse(sc.Bytes())
		if perr != nil {
			continue // línea no JSON: se ignora
		}
		for _, e := range evs {
			if e.Type == "agent.started" {
				if list, ok := e.Payload["skills"].([]string); ok {
					s.skills = list
				}
				if sid, _ := e.Payload["sessionId"].(string); sid != "" && s.SessionID == "" {
					s.SessionID = sid
					r.st.SaveStep(s.Step)
				}
			}
			r.event(*run, s.ID, e.Type, e.Summary, e.Payload)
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

// ---------- utilidades ----------

func (r *Runner) addCost(run *store.Run, s *step, res *claude.Result) {
	if res == nil {
		return
	}
	s.CostUSD, s.Turns = res.CostUSD, res.Turns
	if s.SessionID == "" {
		s.SessionID = res.SessionID
	}
	run.CostUSD += res.CostUSD
	run.Turns += res.Turns
	r.st.SaveRun(*run)
}

func (r *Runner) countRole(runID, role string) int {
	steps, _ := r.st.ListSteps(runID)
	n := 0
	for _, s := range steps {
		if s.Role == role {
			n++
		}
	}
	return n
}

func (r *Runner) cancelRun(run store.Run) {
	r.finish(run, store.RunCanceled, store.TaskFailed, "cancelada por el usuario", "run.canceled", "Ejecución cancelada")
}

func (r *Runner) failRun(run store.Run, msg string) {
	r.finish(run, store.RunFailed, store.TaskFailed, msg, "run.failed", "Falló: "+msg)
}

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
	run.FinishedAt = store.Now()
	r.st.SaveRun(run)
	r.st.SetTaskStatus(run.TaskID, taskStatus)
	r.event(run, "", evType, summary, map[string]any{"error": errMsg})
	r.emit.Changed(run.ProjectID, run.TaskID, run.ID)
}

// event persiste primero y luego publica a la interfaz.
func (r *Runner) event(run store.Run, stepID, typ, summary string, payload any) {
	e, err := r.st.AppendEvent(run, stepID, typ, summary, payload)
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

func roleName(role string) string {
	switch role {
	case store.RolePlan:
		return "Planificador"
	case store.RoleImplement:
		return "Programador"
	case store.RoleTest:
		return "Pruebas"
	case store.RoleReview:
		return "Revisor"
	case store.RoleHuman:
		return "Tú"
	}
	return role
}

func errText(err error, res *claude.Result) string {
	if err != nil {
		return err.Error()
	}
	if res != nil && res.Text != "" {
		return clip(res.Text, 300)
	}
	return "el agente no entregó un resultado"
}

func formatFindings(rev *Review) string {
	var b strings.Builder
	b.WriteString(rev.Resumen + "\n")
	for _, f := range rev.Hallazgos {
		fmt.Fprintf(&b, "- [%s] %s\n", f.Severidad, f.Detalle)
	}
	return b.String()
}

func clip(s string, n int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= n {
		return string(r)
	}
	return string(r[:n]) + "…"
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return "…" + s[len(s)-n:]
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
