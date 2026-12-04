package main

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"missioncontrol/internal/gitx"
	"missioncontrol/internal/procx"
	"missioncontrol/internal/runner"
	"missioncontrol/internal/store"
)

// MissionService es la fachada que expone el núcleo a la interfaz (puente Wails).
// Mantiene la lógica en los paquetes internos; aquí solo se valida y delega.
type MissionService struct {
	st  *store.Store
	run *runner.Runner
}

// wailsEmitter publica los cambios del núcleo como eventos de Wails.
type wailsEmitter struct{}

func (wailsEmitter) Event(e store.Event) {
	if app := application.Get(); app != nil {
		app.Event.Emit("mc:event", e)
	}
}

func (wailsEmitter) Changed(projectID, taskID, runID string) {
	if app := application.Get(); app != nil {
		app.Event.Emit("mc:changed", map[string]string{"projectId": projectID, "taskId": taskID, "runId": runID})
	}
}

// ---------- estado general ----------

type SystemStatus struct {
	ClaudeFound   bool   `json:"claudeFound"`
	ClaudeVersion string `json:"claudeVersion"`
	ActiveRuns    int    `json:"activeRuns"`
	DataDir       string `json:"dataDir"`
}

func (s *MissionService) Status() SystemStatus {
	st := SystemStatus{ActiveRuns: s.run.ActiveCount(), DataDir: dataDir()}
	if out, err := procx.Output(context.Background(), "", "claude", "--version"); err == nil {
		st.ClaudeFound, st.ClaudeVersion = true, strings.TrimSpace(out)
	}
	return st
}

// ---------- proyectos ----------

type RepoInfo struct {
	Root   string `json:"root"`
	Branch string `json:"branch"`
	Name   string `json:"name"`
}

// PickFolder abre el selector de carpetas del sistema.
func (s *MissionService) PickFolder() (string, error) {
	return application.Get().Dialog.OpenFile().
		SetTitle("Selecciona el repositorio del proyecto").
		CanChooseDirectories(true).CanChooseFiles(false).
		PromptForSingleSelection()
}

// InspectRepo valida que la carpeta sea un repositorio git y sugiere valores.
func (s *MissionService) InspectRepo(path string) (RepoInfo, error) {
	ctx := context.Background()
	root, err := gitx.TopLevel(ctx, path)
	if err != nil {
		return RepoInfo{}, err
	}
	root = filepath.Clean(root)
	branch, _ := gitx.CurrentBranch(ctx, root)
	return RepoInfo{Root: root, Branch: branch, Name: filepath.Base(root)}, nil
}

func (s *MissionService) ListProjects() ([]store.ProjectSummary, error) {
	ps, err := s.st.ListProjects()
	if ps == nil {
		ps = []store.ProjectSummary{}
	}
	return ps, err
}

func (s *MissionService) GetProject(id string) (store.Project, error) { return s.st.GetProject(id) }

func (s *MissionService) CreateProject(name, path, baseBranch, testCommand string) (store.Project, error) {
	info, err := s.InspectRepo(path)
	if err != nil {
		return store.Project{}, err
	}
	p := store.Project{
		Name:        strings.TrimSpace(name),
		RepoPath:    info.Root,
		BaseBranch:  strings.TrimSpace(baseBranch),
		TestCommand: strings.TrimSpace(testCommand),
		UsePlanner:  true,
		UseReviewer: true,
		MaxFixes:    2,
	}
	if p.Name == "" {
		p.Name = info.Name
	}
	if p.BaseBranch == "" || p.BaseBranch == "HEAD" {
		p.BaseBranch = info.Branch
	}
	if err := gitx.ValidateBaseBranch(context.Background(), p.RepoPath, p.BaseBranch); err != nil {
		return store.Project{}, err
	}
	if err := s.st.CreateProject(&p); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return store.Project{}, errors.New("ese repositorio ya está registrado")
		}
		return store.Project{}, err
	}
	return p, nil
}

// UpdateProject guarda nombre, rama, pruebas y la configuración del equipo.
// La ruta del repositorio no cambia después de registrarlo.
func (s *MissionService) UpdateProject(p store.Project) error {
	cur, err := s.st.GetProject(p.ID)
	if err != nil {
		return err
	}
	p.RepoPath = cur.RepoPath
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		p.Name = cur.Name
	}
	p.BaseBranch = strings.TrimSpace(p.BaseBranch)
	p.TestCommand = strings.TrimSpace(p.TestCommand)
	p.Model = strings.TrimSpace(p.Model)
	if p.MaxFixes < 0 {
		p.MaxFixes = 0
	}
	if p.MaxFixes > 5 {
		p.MaxFixes = 5
	}
	if err := gitx.ValidateBaseBranch(context.Background(), p.RepoPath, p.BaseBranch); err != nil {
		return err
	}
	return s.st.UpdateProject(p)
}

func (s *MissionService) DeleteProject(id string) error {
	runs, _ := s.st.ActiveRuns()
	for _, r := range runs {
		if r.ProjectID == id {
			return errors.New("el proyecto tiene ejecuciones en curso")
		}
	}
	return s.st.DeleteProject(id)
}

// ---------- tareas ----------

func (s *MissionService) ListTasks(projectID string) ([]store.Task, error) {
	return s.st.ListTasks(projectID)
}

// CreateTask crea una tarea. reference es la ruta opcional de un documento que el
// equipo usará como fuente de verdad (PDF, TXT, Markdown o imagen).
func (s *MissionService) CreateTask(projectID, title, goal, acceptance, reference string) (store.Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return store.Task{}, errors.New("la tarea necesita un título")
	}
	ref, err := cleanRef(reference)
	if err != nil {
		return store.Task{}, err
	}
	t := store.Task{ProjectID: projectID, Title: title, Goal: strings.TrimSpace(goal), Acceptance: strings.TrimSpace(acceptance), Reference: ref}
	return t, s.st.CreateTask(&t)
}

func (s *MissionService) UpdateTask(id, title, goal, acceptance, reference string) error {
	if strings.TrimSpace(title) == "" {
		return errors.New("la tarea necesita un título")
	}
	ref, err := cleanRef(reference)
	if err != nil {
		return err
	}
	return s.st.UpdateTaskText(id, strings.TrimSpace(title), strings.TrimSpace(goal), strings.TrimSpace(acceptance), ref)
}

func cleanRef(p string) (string, error) {
	if strings.TrimSpace(p) == "" {
		return "", nil
	}
	return runner.ValidateDoc(p)
}

// PickDocument abre el selector de archivos para elegir un documento de requisitos.
func (s *MissionService) PickDocument() (string, error) {
	return application.Get().Dialog.OpenFile().
		SetTitle("Elige un documento (PDF, TXT, Markdown o imagen)").
		CanChooseFiles(true).CanChooseDirectories(false).
		AddFilter("Documentos", "*.pdf;*.txt;*.md;*.markdown;*.png;*.jpg;*.jpeg").
		AddFilter("Todos los archivos", "*.*").
		PromptForSingleSelection()
}

// DraftTasksFromDocument lee el documento junto con el repositorio y propone tareas.
// No crea nada: la interfaz muestra las propuestas para que la persona elija.
func (s *MissionService) DraftTasksFromDocument(projectID, path, hint string) (runner.DraftResult, error) {
	return s.run.DraftFromDocument(projectID, path, hint)
}

func (s *MissionService) DeleteTask(id string) error {
	t, err := s.st.GetTask(id)
	if err != nil {
		return err
	}
	if t.Status == store.TaskRunning || t.Status == store.TaskReview {
		return errors.New("cancela o descarta la ejecución antes de borrar la tarea")
	}
	return s.st.DeleteTask(id)
}

// ---------- ejecuciones ----------

func (s *MissionService) StartTask(taskID string) (store.Run, error)  { return s.run.StartTask(taskID) }
func (s *MissionService) ListRuns(taskID string) ([]store.Run, error) { return s.st.ListRuns(taskID) }
func (s *MissionService) ListEvents(runID string) ([]store.Event, error) {
	ev, err := s.st.ListEvents(runID)
	if ev == nil {
		ev = []store.Event{}
	}
	return ev, err
}

// ListSteps devuelve los pasos del equipo (planificar, programar, probar, revisar, decidir).
func (s *MissionService) ListSteps(runID string) ([]store.Step, error) {
	st, err := s.st.ListSteps(runID)
	if st == nil {
		st = []store.Step{}
	}
	return st, err
}
func (s *MissionService) CancelRun(runID string) error  { return s.run.Cancel(runID) }
func (s *MissionService) ApproveRun(runID string) error { return s.run.Approve(runID) }
func (s *MissionService) DiscardRun(runID string) error { return s.run.Discard(runID) }
func (s *MissionService) ReturnRun(runID, feedback string) (store.Run, error) {
	return s.run.ReturnRun(runID, feedback)
}
func (s *MissionService) GetDiff(runID string) (string, error) { return s.run.Diff(runID) }

// dataDir es la carpeta local de datos (%APPDATA%\MissionControl en Windows).
func dataDir() string {
	if d := os.Getenv("MISSIONCONTROL_DATA"); d != "" {
		return d
	}
	base, err := os.UserConfigDir()
	if err != nil {
		base = "."
	}
	return filepath.Join(base, "MissionControl")
}

// repairBaseBranches corrige proyectos registrados con "HEAD" (o vacío) como rama base,
// un error de versiones anteriores: se sustituye por la rama activa real del repositorio.
func repairBaseBranches(st *store.Store) {
	ps, err := st.ListProjects()
	if err != nil {
		return
	}
	ctx := context.Background()
	for _, ps := range ps {
		p := ps.Project
		if p.BaseBranch != "" && p.BaseBranch != "HEAD" {
			continue
		}
		cur, err := gitx.CurrentBranch(ctx, p.RepoPath)
		if err != nil || !gitx.BranchExists(ctx, p.RepoPath, cur) {
			log.Printf("proyecto %q: rama base %q sin corregir (%v)", p.Name, p.BaseBranch, err)
			continue
		}
		p.BaseBranch = cur
		if err := st.UpdateProject(p); err == nil {
			log.Printf("proyecto %q: rama base corregida a %q", p.Name, cur)
		}
	}
}
