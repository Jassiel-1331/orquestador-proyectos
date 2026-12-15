// Package store guarda el estado de RepoHive en SQLite.
//
// Regla principal: los eventos solo se agregan (nunca se editan) y el estado
// actual de tareas, ejecuciones y pasos se actualiza junto con ellos.
package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite" // driver SQLite en Go puro (sin CGO)
)

// Estados de una tarea.
const (
	TaskPending   = "pendiente"
	TaskRunning   = "ejecutando"
	TaskReview    = "revision"
	TaskFailed    = "fallida"
	TaskCompleted = "completada"
)

// Estados de una ejecución (un recorrido completo del equipo por una tarea).
const (
	RunRunning     = "ejecutando"
	RunReview      = "revision" // esperando la decisión humana
	RunFailed      = "fallida"
	RunApproved    = "aprobada"
	RunDiscarded   = "descartada"
	RunCanceled    = "cancelada"
	RunInterrupted = "interrumpida"
)

// Roles del equipo. Cada rol es un carril del diagrama.
const (
	RolePlan      = "plan"      // planificador (Claude, solo lectura)
	RoleImplement = "implement" // programador (Claude, edita el worktree)
	RoleTest      = "test"      // pruebas del proyecto (comando local)
	RoleReview    = "review"    // revisor (Claude, solo lectura)
	RoleHuman     = "human"     // compuerta humana
)

// Estados de un paso.
const (
	StepRunning     = "running"
	StepOK          = "ok"
	StepReturned    = "returned" // terminó y devolvió el trabajo al programador
	StepFailed      = "failed"
	StepWarn        = "warn" // terminó con un problema no bloqueante
	StepWaiting     = "waiting"
	StepCanceled    = "canceled"
	StepInterrupted = "interrupted"
)

type Project struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	RepoPath    string `json:"repoPath"`
	BaseBranch  string `json:"baseBranch"`
	TestCommand string `json:"testCommand"`
	UsePlanner  bool   `json:"usePlanner"`
	UseReviewer bool   `json:"useReviewer"`
	MaxFixes    int    `json:"maxFixes"`   // correcciones automáticas antes de pedir ayuda humana
	Model       string `json:"model"`      // modelo de Claude ("" = el del CLI)
	RunCommand  string `json:"runCommand"` // cómo levantar el proyecto ("" = detectarlo)
	Skills      string `json:"skills"`     // qué skills usa el equipo: catalogo | instaladas | no
	AllowWeb    bool   `json:"allowWeb"`   // el programador puede usar WebFetch y WebSearch (RN-09)
	CreatedAt   string `json:"createdAt"`
}

// ProjectSummary es la fila del panel global.
type ProjectSummary struct {
	Project
	Counts    map[string]int `json:"counts"`
	LastEvent *Event         `json:"lastEvent"`
}

type Task struct {
	ID         string `json:"id"`
	ProjectID  string `json:"projectId"`
	Title      string `json:"title"`
	Goal       string `json:"goal"`
	Acceptance string `json:"acceptance"`
	Reference  string `json:"reference"` // documento de referencia (ruta absoluta) o vacío
	Status     string `json:"status"`
	CreatedAt  string `json:"createdAt"`
	UpdatedAt  string `json:"updatedAt"`
}

type Run struct {
	ID           string  `json:"id"`
	TaskID       string  `json:"taskId"`
	ProjectID    string  `json:"projectId"`
	Attempt      int     `json:"attempt"`
	Status       string  `json:"status"`
	Stage        string  `json:"stage"` // rol activo
	Branch       string  `json:"branch"`
	WorktreePath string  `json:"worktreePath"`
	BaseCommit   string  `json:"baseCommit"`
	SessionID    string  `json:"sessionId"` // sesión del programador (se reanuda en cada corrección)
	Feedback     string  `json:"feedback"`
	CostUSD      float64 `json:"costUsd"`
	Turns        int     `json:"turns"`
	Error        string  `json:"error"`
	DiffStat     string  `json:"diffStat"`
	MergeCommit  string  `json:"mergeCommit"` // commit de fusión en la rama base (si se aprobó)
	StartedAt    string  `json:"startedAt"`
	FinishedAt   string  `json:"finishedAt"`
}

// Step es una intervención de un rol dentro de una ejecución: una tarjeta del carril.
type Step struct {
	ID         string          `json:"id"`
	RunID      string          `json:"runId"`
	Seq        int             `json:"seq"`
	Role       string          `json:"role"`
	Iteration  int             `json:"iteration"`
	Status     string          `json:"status"`
	Title      string          `json:"title"`
	Summary    string          `json:"summary"`
	Detail     json.RawMessage `json:"detail"`
	SessionID  string          `json:"sessionId"`
	CostUSD    float64         `json:"costUsd"`
	Turns      int             `json:"turns"`
	StartedAt  string          `json:"startedAt"`
	FinishedAt string          `json:"finishedAt"`
}

type Event struct {
	ID      int64           `json:"id"`
	RunID   string          `json:"runId"`
	StepID  string          `json:"stepId"`
	TaskID  string          `json:"taskId"`
	Type    string          `json:"type"`
	At      string          `json:"at"`
	Summary string          `json:"summary"`
	Payload json.RawMessage `json:"payload"`
}

var ErrNotFound = errors.New("no encontrado")

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite: un solo escritor; simplifica la concurrencia
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migración: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	if _, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS projects (
  id TEXT PRIMARY KEY, name TEXT NOT NULL, repo_path TEXT NOT NULL UNIQUE,
  base_branch TEXT NOT NULL, test_command TEXT NOT NULL DEFAULT '', created_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS tasks (
  id TEXT PRIMARY KEY, project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  title TEXT NOT NULL, goal TEXT NOT NULL DEFAULT '', acceptance TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL, created_at TEXT NOT NULL, updated_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS runs (
  id TEXT PRIMARY KEY, task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
  project_id TEXT NOT NULL, attempt INTEGER NOT NULL, status TEXT NOT NULL, stage TEXT NOT NULL,
  branch TEXT NOT NULL, worktree_path TEXT NOT NULL, base_commit TEXT NOT NULL,
  session_id TEXT NOT NULL DEFAULT '', feedback TEXT NOT NULL DEFAULT '',
  cost_usd REAL NOT NULL DEFAULT 0, turns INTEGER NOT NULL DEFAULT 0, error TEXT NOT NULL DEFAULT '',
  diff_stat TEXT NOT NULL DEFAULT '', started_at TEXT NOT NULL, finished_at TEXT NOT NULL DEFAULT '');
CREATE TABLE IF NOT EXISTS steps (
  id TEXT PRIMARY KEY, run_id TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
  seq INTEGER NOT NULL, role TEXT NOT NULL, iteration INTEGER NOT NULL, status TEXT NOT NULL,
  title TEXT NOT NULL DEFAULT '', summary TEXT NOT NULL DEFAULT '', detail TEXT NOT NULL DEFAULT '{}',
  session_id TEXT NOT NULL DEFAULT '', cost_usd REAL NOT NULL DEFAULT 0, turns INTEGER NOT NULL DEFAULT 0,
  started_at TEXT NOT NULL, finished_at TEXT NOT NULL DEFAULT '');
CREATE TABLE IF NOT EXISTS events (
  id INTEGER PRIMARY KEY AUTOINCREMENT, run_id TEXT NOT NULL, task_id TEXT NOT NULL,
  project_id TEXT NOT NULL, type TEXT NOT NULL, at TEXT NOT NULL, summary TEXT NOT NULL,
  payload TEXT NOT NULL DEFAULT '{}');
CREATE INDEX IF NOT EXISTS idx_events_run ON events(run_id, id);
CREATE INDEX IF NOT EXISTS idx_events_project ON events(project_id, id);
CREATE INDEX IF NOT EXISTS idx_runs_task ON runs(task_id, attempt);
CREATE INDEX IF NOT EXISTS idx_steps_run ON steps(run_id, seq);
`); err != nil {
		return err
	}
	// Columnas añadidas después de la primera versión.
	adds := []struct{ table, col, def string }{
		{"projects", "use_planner", "INTEGER NOT NULL DEFAULT 1"},
		{"projects", "use_reviewer", "INTEGER NOT NULL DEFAULT 1"},
		{"projects", "max_fixes", "INTEGER NOT NULL DEFAULT 2"},
		{"projects", "model", "TEXT NOT NULL DEFAULT ''"},
		{"events", "step_id", "TEXT NOT NULL DEFAULT ''"},
		{"tasks", "reference", "TEXT NOT NULL DEFAULT ''"},
		{"projects", "run_command", "TEXT NOT NULL DEFAULT ''"},
		{"runs", "merge_commit", "TEXT NOT NULL DEFAULT ''"},
		{"projects", "skills", "TEXT NOT NULL DEFAULT 'catalogo'"},
		{"projects", "allow_web", "INTEGER NOT NULL DEFAULT 0"},
	}
	for _, a := range adds {
		if err := s.addColumn(a.table, a.col, a.def); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) addColumn(table, col, def string) error {
	rows, err := s.db.Query(`SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		rows.Scan(&name)
		if name == col {
			return nil
		}
	}
	rows.Close()
	_, err = s.db.Exec(fmt.Sprintf(`ALTER TABLE %s ADD COLUMN %s %s`, table, col, def))
	return err
}

// Now devuelve la marca de tiempo usada en toda la base.
func Now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

// NewID genera un identificador único.
func NewID() string { return uuid.NewString() }

// ---------- Proyectos ----------

const projectCols = `id,name,repo_path,base_branch,test_command,use_planner,use_reviewer,max_fixes,model,run_command,skills,allow_web,created_at`

func scanProject(r interface{ Scan(...any) error }, p *Project) error {
	return r.Scan(&p.ID, &p.Name, &p.RepoPath, &p.BaseBranch, &p.TestCommand, &p.UsePlanner, &p.UseReviewer, &p.MaxFixes, &p.Model, &p.RunCommand, &p.Skills, &p.AllowWeb, &p.CreatedAt)
}

func (s *Store) CreateProject(p *Project) error {
	p.ID, p.CreatedAt = NewID(), Now()
	if p.Skills == "" {
		p.Skills = "catalogo"
	}
	_, err := s.db.Exec(`INSERT INTO projects(`+projectCols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		p.ID, p.Name, p.RepoPath, p.BaseBranch, p.TestCommand, p.UsePlanner, p.UseReviewer, p.MaxFixes, p.Model, p.RunCommand, p.Skills, p.AllowWeb, p.CreatedAt)
	return err
}

func (s *Store) UpdateProject(p Project) error {
	_, err := s.db.Exec(`UPDATE projects SET name=?, base_branch=?, test_command=?, use_planner=?, use_reviewer=?, max_fixes=?, model=?, run_command=?, skills=?, allow_web=? WHERE id=?`,
		p.Name, p.BaseBranch, p.TestCommand, p.UsePlanner, p.UseReviewer, p.MaxFixes, p.Model, p.RunCommand, p.Skills, p.AllowWeb, p.ID)
	return err
}

func (s *Store) GetProject(id string) (Project, error) {
	var p Project
	err := scanProject(s.db.QueryRow(`SELECT `+projectCols+` FROM projects WHERE id=?`, id), &p)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

func (s *Store) DeleteProject(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM events WHERE project_id=?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM projects WHERE id=?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) ListProjects() ([]ProjectSummary, error) {
	rows, err := s.db.Query(`SELECT ` + projectCols + ` FROM projects ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	out := []ProjectSummary{}
	for rows.Next() {
		var p ProjectSummary
		if err := scanProject(rows, &p.Project); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, p)
	}
	rows.Close()
	for i := range out {
		out[i].Counts = map[string]int{}
		cr, err := s.db.Query(`SELECT status, COUNT(*) FROM tasks WHERE project_id=? GROUP BY status`, out[i].ID)
		if err != nil {
			return nil, err
		}
		for cr.Next() {
			var st string
			var n int
			cr.Scan(&st, &n)
			out[i].Counts[st] = n
		}
		cr.Close()
		evs, err := s.queryEvents(`WHERE project_id=? AND type NOT IN ('tool.finished','agent.limits') ORDER BY id DESC LIMIT 1`, out[i].ID)
		if err != nil {
			return nil, err
		}
		if len(evs) > 0 {
			out[i].LastEvent = &evs[0]
		}
	}
	return out, nil
}

// ---------- Tareas ----------

func (s *Store) CreateTask(t *Task) error {
	t.ID, t.Status = NewID(), TaskPending
	t.CreatedAt = Now()
	t.UpdatedAt = t.CreatedAt
	_, err := s.db.Exec(`INSERT INTO tasks(id,project_id,title,goal,acceptance,reference,status,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?)`,
		t.ID, t.ProjectID, t.Title, t.Goal, t.Acceptance, t.Reference, t.Status, t.CreatedAt, t.UpdatedAt)
	return err
}

func (s *Store) UpdateTaskText(id, title, goal, acceptance, reference string) error {
	_, err := s.db.Exec(`UPDATE tasks SET title=?, goal=?, acceptance=?, reference=?, updated_at=? WHERE id=?`, title, goal, acceptance, reference, Now(), id)
	return err
}

func (s *Store) SetTaskStatus(id, status string) error {
	_, err := s.db.Exec(`UPDATE tasks SET status=?, updated_at=? WHERE id=?`, status, Now(), id)
	return err
}

func (s *Store) DeleteTask(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM events WHERE task_id=?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM tasks WHERE id=?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

const taskCols = `id,project_id,title,goal,acceptance,reference,status,created_at,updated_at`

func scanTask(r interface{ Scan(...any) error }) (Task, error) {
	var t Task
	err := r.Scan(&t.ID, &t.ProjectID, &t.Title, &t.Goal, &t.Acceptance, &t.Reference, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	return t, err
}

func (s *Store) GetTask(id string) (Task, error) {
	t, err := scanTask(s.db.QueryRow(`SELECT `+taskCols+` FROM tasks WHERE id=?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return t, ErrNotFound
	}
	return t, err
}

func (s *Store) ListTasks(projectID string) ([]Task, error) {
	rows, err := s.db.Query(`SELECT `+taskCols+` FROM tasks WHERE project_id=? ORDER BY created_at DESC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Task{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// ---------- Ejecuciones ----------

const runCols = `id,task_id,project_id,attempt,status,stage,branch,worktree_path,base_commit,session_id,feedback,cost_usd,turns,error,diff_stat,merge_commit,started_at,finished_at`

func scanRun(r interface{ Scan(...any) error }) (Run, error) {
	var x Run
	err := r.Scan(&x.ID, &x.TaskID, &x.ProjectID, &x.Attempt, &x.Status, &x.Stage, &x.Branch, &x.WorktreePath,
		&x.BaseCommit, &x.SessionID, &x.Feedback, &x.CostUSD, &x.Turns, &x.Error, &x.DiffStat, &x.MergeCommit, &x.StartedAt, &x.FinishedAt)
	return x, err
}

func (s *Store) CreateRun(r *Run) error {
	r.ID, r.StartedAt = NewID(), Now()
	_, err := s.db.Exec(`INSERT INTO runs(`+runCols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.ID, r.TaskID, r.ProjectID, r.Attempt, r.Status, r.Stage, r.Branch, r.WorktreePath, r.BaseCommit,
		r.SessionID, r.Feedback, r.CostUSD, r.Turns, r.Error, r.DiffStat, r.MergeCommit, r.StartedAt, r.FinishedAt)
	return err
}

// SaveRun guarda todos los campos mutables de la ejecución.
func (s *Store) SaveRun(r Run) error {
	_, err := s.db.Exec(`UPDATE runs SET status=?, stage=?, session_id=?, feedback=?, cost_usd=?, turns=?, error=?, diff_stat=?, merge_commit=?, finished_at=? WHERE id=?`,
		r.Status, r.Stage, r.SessionID, r.Feedback, r.CostUSD, r.Turns, r.Error, r.DiffStat, r.MergeCommit, r.FinishedAt, r.ID)
	return err
}

func (s *Store) GetRun(id string) (Run, error) {
	r, err := scanRun(s.db.QueryRow(`SELECT `+runCols+` FROM runs WHERE id=?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, err
}

func (s *Store) ListRuns(taskID string) ([]Run, error) {
	return s.queryRuns(`WHERE task_id=? ORDER BY attempt DESC`, taskID)
}

func (s *Store) ActiveRuns() ([]Run, error) {
	return s.queryRuns(`WHERE status=?`, RunRunning)
}

func (s *Store) queryRuns(where string, args ...any) ([]Run, error) {
	rows, err := s.db.Query(`SELECT `+runCols+` FROM runs `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Run{}
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) MaxAttempt(taskID string) (int, error) {
	var n sql.NullInt64
	err := s.db.QueryRow(`SELECT MAX(attempt) FROM runs WHERE task_id=?`, taskID).Scan(&n)
	return int(n.Int64), err
}

// ---------- Pasos ----------

const stepCols = `id,run_id,seq,role,iteration,status,title,summary,detail,session_id,cost_usd,turns,started_at,finished_at`

func scanStep(r interface{ Scan(...any) error }) (Step, error) {
	var x Step
	var detail string
	err := r.Scan(&x.ID, &x.RunID, &x.Seq, &x.Role, &x.Iteration, &x.Status, &x.Title, &x.Summary, &detail,
		&x.SessionID, &x.CostUSD, &x.Turns, &x.StartedAt, &x.FinishedAt)
	x.Detail = json.RawMessage(detail)
	return x, err
}

// CreateStep agrega una tarjeta al final del recorrido de la ejecución.
func (s *Store) CreateStep(st *Step) error {
	st.ID, st.StartedAt = NewID(), Now()
	if len(st.Detail) == 0 {
		st.Detail = json.RawMessage("{}")
	}
	var seq sql.NullInt64
	if err := s.db.QueryRow(`SELECT MAX(seq) FROM steps WHERE run_id=?`, st.RunID).Scan(&seq); err != nil {
		return err
	}
	st.Seq = int(seq.Int64) + 1
	_, err := s.db.Exec(`INSERT INTO steps(`+stepCols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		st.ID, st.RunID, st.Seq, st.Role, st.Iteration, st.Status, st.Title, st.Summary, string(st.Detail),
		st.SessionID, st.CostUSD, st.Turns, st.StartedAt, st.FinishedAt)
	return err
}

func (s *Store) SaveStep(st Step) error {
	if len(st.Detail) == 0 {
		st.Detail = json.RawMessage("{}")
	}
	_, err := s.db.Exec(`UPDATE steps SET status=?, title=?, summary=?, detail=?, session_id=?, cost_usd=?, turns=?, finished_at=? WHERE id=?`,
		st.Status, st.Title, st.Summary, string(st.Detail), st.SessionID, st.CostUSD, st.Turns, st.FinishedAt, st.ID)
	return err
}

func (s *Store) ListSteps(runID string) ([]Step, error) {
	rows, err := s.db.Query(`SELECT `+stepCols+` FROM steps WHERE run_id=? ORDER BY seq`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Step{}
	for rows.Next() {
		st, err := scanStep(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// OpenSteps devuelve los pasos que no terminaron (para recuperarse tras un cierre).
func (s *Store) OpenSteps(runID string) ([]Step, error) {
	rows, err := s.db.Query(`SELECT `+stepCols+` FROM steps WHERE run_id=? AND status IN (?,?)`, runID, StepRunning, StepWaiting)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Step{}
	for rows.Next() {
		st, err := scanStep(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// ---------- Eventos ----------

// AppendEvent guarda un evento (append-only) y lo devuelve con su id.
func (s *Store) AppendEvent(run Run, stepID, typ, summary string, payload any) (Event, error) {
	raw := []byte("{}")
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return Event{}, err
		}
		raw = b
	}
	e := Event{RunID: run.ID, StepID: stepID, TaskID: run.TaskID, Type: typ, At: Now(), Summary: summary, Payload: raw}
	res, err := s.db.Exec(`INSERT INTO events(run_id,step_id,task_id,project_id,type,at,summary,payload) VALUES(?,?,?,?,?,?,?,?)`,
		e.RunID, e.StepID, e.TaskID, run.ProjectID, e.Type, e.At, e.Summary, string(raw))
	if err != nil {
		return e, err
	}
	e.ID, _ = res.LastInsertId()
	return e, nil
}

func (s *Store) ListEvents(runID string) ([]Event, error) {
	return s.queryEvents(`WHERE run_id=? ORDER BY id`, runID)
}

func (s *Store) queryEvents(where string, args ...any) ([]Event, error) {
	rows, err := s.db.Query(`SELECT id,run_id,step_id,task_id,type,at,summary,payload FROM events `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var e Event
		var p string
		if err := rows.Scan(&e.ID, &e.RunID, &e.StepID, &e.TaskID, &e.Type, &e.At, &e.Summary, &p); err != nil {
			return nil, err
		}
		e.Payload = json.RawMessage(p)
		out = append(out, e)
	}
	return out, rows.Err()
}
