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
	"missioncontrol/internal/preview"
	"missioncontrol/internal/procx"
	"missioncontrol/internal/projectx"
	"missioncontrol/internal/runner"
	"missioncontrol/internal/skills"
	"missioncontrol/internal/store"
)

// MissionService es la fachada que expone el núcleo a la interfaz (puente Wails).
// Mantiene la lógica en los paquetes internos; aquí solo se valida y delega.
type MissionService struct {
	st   *store.Store
	run  *runner.Runner
	prev *preview.Manager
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

func (wailsEmitter) PreviewStatus(s preview.Status) {
	if app := application.Get(); app != nil {
		app.Event.Emit("mc:preview", s)
	}
}

func (wailsEmitter) PreviewLine(l preview.Line) {
	if app := application.Get(); app != nil {
		app.Event.Emit("mc:preview-line", l)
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

// RepoInfo resume una carpeta candidata a proyecto: su estado git y lo que se deduce
// de sus archivos (tipo de proyecto, cómo probarlo y cómo levantarlo).
type RepoInfo struct {
	Root       string             `json:"root"`
	Branch     string             `json:"branch"`
	Name       string             `json:"name"`
	IsRepo     bool               `json:"isRepo"`     // false: Mission Control hará git init
	HasCommits bool               `json:"hasCommits"` // false: Mission Control hará el commit inicial
	Detected   projectx.Detection `json:"detected"`
}

// PickFolder abre el selector de carpetas del sistema.
func (s *MissionService) PickFolder() (string, error) {
	return application.Get().Dialog.OpenFile().
		SetTitle("Selecciona la carpeta del proyecto").
		CanChooseDirectories(true).CanChooseFiles(false).
		PromptForSingleSelection()
}

// PickParentFolder elige dónde crear un proyecto nuevo.
func (s *MissionService) PickParentFolder() (string, error) {
	return application.Get().Dialog.OpenFile().
		SetTitle("¿Dónde quieres crear el proyecto?").
		CanChooseDirectories(true).CanChooseFiles(false).CanCreateDirectories(true).
		PromptForSingleSelection()
}

// InspectRepo analiza la carpeta sin modificarla: si es (o no) un repositorio git,
// su rama y lo que se detecta del proyecto. No falla si aún no es un repositorio.
func (s *MissionService) InspectRepo(path string) (RepoInfo, error) {
	st, err := projectx.Inspect(context.Background(), path)
	if err != nil {
		return RepoInfo{}, err
	}
	return RepoInfo{
		Root: st.Root, Branch: st.Branch, Name: filepath.Base(st.Root),
		IsRepo: st.IsRepo, HasCommits: st.HasCommits,
		Detected: projectx.Detect(st.Root),
	}, nil
}

// DefaultProjectsDir sugiere dónde crear proyectos nuevos: junto al último registrado,
// o en la carpeta personal.
func (s *MissionService) DefaultProjectsDir() string {
	if ps, _ := s.st.ListProjects(); len(ps) > 0 {
		return filepath.Dir(ps[len(ps)-1].RepoPath)
	}
	home, _ := os.UserHomeDir()
	return home
}

func (s *MissionService) ListProjects() ([]store.ProjectSummary, error) {
	ps, err := s.st.ListProjects()
	if ps == nil {
		ps = []store.ProjectSummary{}
	}
	return ps, err
}

func (s *MissionService) GetProject(id string) (store.Project, error) { return s.st.GetProject(id) }

// CreateProject registra una carpeta existente. Si aún no es un repositorio git, o no
// tiene commits, la prepara (git init, .gitignore básico y commit inicial).
func (s *MissionService) CreateProject(name, path, baseBranch, testCommand, runCommand string) (store.Project, error) {
	st, err := projectx.Prepare(context.Background(), path)
	if err != nil {
		return store.Project{}, err
	}
	p := store.Project{
		Name:        strings.TrimSpace(name),
		RepoPath:    st.Root,
		BaseBranch:  strings.TrimSpace(baseBranch),
		TestCommand: strings.TrimSpace(testCommand),
		RunCommand:  strings.TrimSpace(runCommand),
		UsePlanner:  true,
		UseReviewer: true,
		MaxFixes:    2,
	}
	if p.Name == "" {
		p.Name = filepath.Base(st.Root)
	}
	if p.BaseBranch == "" || p.BaseBranch == "HEAD" {
		p.BaseBranch = st.Branch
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

// NewProjectResult es lo que devuelve CreateNewProject.
type NewProjectResult struct {
	Project store.Project `json:"project"`
	TaskID  string        `json:"taskId"` // primera tarea creada a partir de la descripción ("" si no hubo)
}

// CreateNewProject crea un proyecto desde cero: carpeta parent\name con un README,
// repositorio git con commit inicial y, si hay descripción, una primera tarea para que
// el equipo construya la base. Con start=true el equipo empieza en el acto.
func (s *MissionService) CreateNewProject(parent, name, description string, start bool) (NewProjectResult, error) {
	description = strings.TrimSpace(description)
	st, err := projectx.Scaffold(context.Background(), strings.TrimSpace(parent), name, description)
	if err != nil {
		return NewProjectResult{}, err
	}
	p, err := s.CreateProject(name, st.Root, st.Branch, "", "")
	if err != nil {
		return NewProjectResult{}, err
	}
	res := NewProjectResult{Project: p}
	if description == "" {
		return res, nil
	}
	t, err := s.CreateTask(p.ID, "Construir la primera versión",
		description+"\n\nEs un proyecto nuevo: crea la estructura desde cero en la raíz del repositorio. "+
			"No puedes ejecutar instaladores ni generadores (npm create, npm install…): escribe tú los archivos, "+
			"incluido el de dependencias (p. ej. package.json). Explica en el README cómo instalarlo y levantarlo.",
		"- El proyecto se instala y arranca con un solo comando de desarrollo (p. ej. npm run dev).\n- Cumple lo descrito en el objetivo.\n- El README explica cómo levantarlo.",
		"")
	if err != nil {
		return res, err
	}
	res.TaskID = t.ID
	if start {
		if _, err := s.run.StartTask(t.ID); err != nil {
			return res, err
		}
	}
	return res, nil
}

// DetectCommands vuelve a analizar el repositorio del proyecto (p. ej. después de que
// el equipo lo haya construido) y sugiere cómo probarlo y levantarlo.
func (s *MissionService) DetectCommands(projectID string) (projectx.Detection, error) {
	p, err := s.st.GetProject(projectID)
	if err != nil {
		return projectx.Detection{}, err
	}
	return projectx.Detect(p.RepoPath), nil
}

// ListSkills devuelve las skills que el equipo puede usar en el proyecto: las
// instaladas (del repositorio y de la persona) y las del catálogo de plugins.
func (s *MissionService) ListSkills(projectID string) (skills.Inventory, error) {
	p, err := s.st.GetProject(projectID)
	if err != nil {
		return skills.Inventory{}, err
	}
	return skills.Discover(p.RepoPath, skills.Home()), nil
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
	p.RunCommand = strings.TrimSpace(p.RunCommand)
	p.Model = strings.TrimSpace(p.Model)
	switch p.Skills {
	case skills.ModeCatalog, skills.ModeInstalled, skills.ModeOff:
	default:
		p.Skills = cur.Skills
	}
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
	s.prev.Stop(id)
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
func (s *MissionService) CancelRun(runID string) error { return s.run.Cancel(runID) }

// ApproveRun y DiscardRun detienen antes la vista previa del worktree: en Windows un
// servidor en marcha bloquea sus archivos y no se podría borrar.
func (s *MissionService) ApproveRun(runID string) error {
	s.prev.Stop(runID)
	return s.run.Approve(runID)
}
func (s *MissionService) DiscardRun(runID string) error {
	s.prev.Stop(runID)
	return s.run.Discard(runID)
}
func (s *MissionService) ReturnRun(runID, feedback string) (store.Run, error) {
	return s.run.ReturnRun(runID, feedback)
}
func (s *MissionService) GetDiff(runID string) (string, error) { return s.run.Diff(runID) }

// ---------- levantar el proyecto ----------

// StartPreview levanta el proyecto para verlo funcionar. Sin runID usa el repositorio
// principal; con runID, el worktree de esa ejecución (para probar antes de aprobar).
// El comando sale de los ajustes o, si están vacíos, de la detección automática; si
// faltan dependencias (p. ej. node_modules) se instalan primero.
func (s *MissionService) StartPreview(projectID, runID string) (preview.Status, error) {
	p, err := s.st.GetProject(projectID)
	if err != nil {
		return preview.Status{}, err
	}
	key, dir := projectID, p.RepoPath
	if runID != "" {
		r, err := s.st.GetRun(runID)
		if err != nil {
			return preview.Status{}, err
		}
		if fi, err := os.Stat(r.WorktreePath); err != nil || !fi.IsDir() {
			return preview.Status{}, errors.New("la copia de trabajo de esta ejecución ya no existe")
		}
		key, dir = runID, r.WorktreePath
	}
	det := projectx.Detect(dir)
	command := p.RunCommand
	if command == "" {
		command = det.RunCommand
	}
	static := command == "" && det.Static
	if static && det.Dir != "" {
		dir = filepath.Join(dir, det.Dir)
	}
	if det.PackageManager != "" {
		// Que las dependencias instaladas nunca entren en el diff del equipo.
		gitx.ExcludeLocally(context.Background(), dir, "node_modules/")
	}
	if command != "" && det.InstallCommand != "" {
		command = det.InstallCommand + " && " + command
	}
	return s.prev.Start(key, dir, command, static)
}

// StopPreview detiene lo que se levantó con StartPreview (key = proyecto o ejecución).
func (s *MissionService) StopPreview(key string) { s.prev.Stop(key) }

// GetPreview devuelve el estado y la salida reciente de una vista previa.
func (s *MissionService) GetPreview(key string) preview.Status { return s.prev.Get(key) }

// OpenURL abre una dirección en el navegador predeterminado.
func (s *MissionService) OpenURL(url string) error {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return errors.New("solo se pueden abrir direcciones http(s)")
	}
	return application.Get().Browser.OpenURL(url)
}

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
