// Package store guarda el estado de Mission Control en SQLite.
//
// Regla principal: los eventos solo se agregan (nunca se editan) y el estado
// actual de tareas y ejecuciones se actualiza junto con ellos.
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

// Estados de una ejecución.
const (
	RunRunning     = "ejecutando"
	RunTesting     = "probando"
	RunReview      = "revision"
	RunFailed      = "fallida"
	RunApproved    = "aprobada"
	RunReturned    = "devuelta"
	RunDiscarded   = "descartada"
	RunCanceled    = "cancelada"
	RunInterrupted = "interrumpida"
)

// Etapas visibles del flujo de una ejecución.
const (
	StageImplement = "implementacion"
	StageTest      = "pruebas"
	StageReview    = "revision"
	StageDone      = "entregada"
)

type Project struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	RepoPath    string `json:"repoPath"`
	BaseBranch  string `json:"baseBranch"`
	TestCommand string `json:"testCommand"`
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
	Stage        string  `json:"stage"`
	Branch       string  `json:"branch"`
	WorktreePath string  `json:"worktreePath"`
	BaseCommit   string  `json:"baseCommit"`
	SessionID    string  `json:"sessionId"`
	Feedback     string  `json:"feedback"`
	CostUSD      float64 `json:"costUsd"`
	Turns        int     `json:"turns"`
	Error        string  `json:"error"`
	DiffStat     string  `json:"diffStat"`
	StartedAt    string  `json:"startedAt"`
	FinishedAt   string  `json:"finishedAt"`
}

type Event struct {
	ID      int64           `json:"id"`
	RunID   string          `json:"runId"`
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
	_, err := s.db.Exec(`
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
CREATE TABLE IF NOT EXISTS events (
  id INTEGER PRIMARY KEY AUTOINCREMENT, run_id TEXT NOT NULL, task_id TEXT NOT NULL,
  project_id TEXT NOT NULL, type TEXT NOT NULL, at TEXT NOT NULL, summary TEXT NOT NULL,
  payload TEXT NOT NULL DEFAULT '{}');
CREATE INDEX IF NOT EXISTS idx_events_run ON events(run_id, id);
CREATE INDEX IF NOT EXISTS idx_events_project ON events(project_id, id);
CREATE INDEX IF NOT EXISTS idx_runs_task ON runs(task_id, attempt);
`)
	return err
}

func now() string { return time.Now().UTC().Format(time.RFC3339Nano) }

// NewID genera un identificador único.
func NewID() string { return uuid.NewString() }

// ---------- Proyectos ----------

func (s *Store) CreateProject(p *Project) error {
	p.ID, p.CreatedAt = NewID(), now()
	_, err := s.db.Exec(`INSERT INTO projects(id,name,repo_path,base_branch,test_command,created_at) VALUES(?,?,?,?,?,?)`,
		p.ID, p.Name, p.RepoPath, p.BaseBranch, p.TestCommand, p.CreatedAt)
	return err
}

func (s *Store) UpdateProject(p Project) error {
	_, err := s.db.Exec(`UPDATE projects SET name=?, base_branch=?, test_command=? WHERE id=?`,
		p.Name, p.BaseBranch, p.TestCommand, p.ID)
	return err
}

func (s *Store) GetProject(id string) (Project, error) {
	var p Project
	err := s.db.QueryRow(`SELECT id,name,repo_path,base_branch,test_command,created_at FROM projects WHERE id=?`, id).
		Scan(&p.ID, &p.Name, &p.RepoPath, &p.BaseBranch, &p.TestCommand, &p.CreatedAt)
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
	rows, err := s.db.Query(`SELECT id,name,repo_path,base_branch,test_command,created_at FROM projects ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	var out []ProjectSummary
	for rows.Next() {
		var p ProjectSummary
		if err := rows.Scan(&p.ID, &p.Name, &p.RepoPath, &p.BaseBranch, &p.TestCommand, &p.CreatedAt); err != nil {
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
		evs, err := s.queryEvents(`WHERE project_id=? ORDER BY id DESC LIMIT 1`, out[i].ID)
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
	t.CreatedAt = now()
	t.UpdatedAt = t.CreatedAt
	_, err := s.db.Exec(`INSERT INTO tasks(id,project_id,title,goal,acceptance,status,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?)`,
		t.ID, t.ProjectID, t.Title, t.Goal, t.Acceptance, t.Status, t.CreatedAt, t.UpdatedAt)
	return err
}

func (s *Store) UpdateTaskText(id, title, goal, acceptance string) error {
	_, err := s.db.Exec(`UPDATE tasks SET title=?, goal=?, acceptance=?, updated_at=? WHERE id=?`, title, goal, acceptance, now(), id)
	return err
}

func (s *Store) SetTaskStatus(id, status string) error {
	_, err := s.db.Exec(`UPDATE tasks SET status=?, updated_at=? WHERE id=?`, status, now(), id)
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

const taskCols = `id,project_id,title,goal,acceptance,status,created_at,updated_at`

func scanTask(r interface{ Scan(...any) error }) (Task, error) {
	var t Task
	err := r.Scan(&t.ID, &t.ProjectID, &t.Title, &t.Goal, &t.Acceptance, &t.Status, &t.CreatedAt, &t.UpdatedAt)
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

const runCols = `id,task_id,project_id,attempt,status,stage,branch,worktree_path,base_commit,session_id,feedback,cost_usd,turns,error,diff_stat,started_at,finished_at`

func scanRun(r interface{ Scan(...any) error }) (Run, error) {
	var x Run
	err := r.Scan(&x.ID, &x.TaskID, &x.ProjectID, &x.Attempt, &x.Status, &x.Stage, &x.Branch, &x.WorktreePath,
		&x.BaseCommit, &x.SessionID, &x.Feedback, &x.CostUSD, &x.Turns, &x.Error, &x.DiffStat, &x.StartedAt, &x.FinishedAt)
	return x, err
}

func (s *Store) CreateRun(r *Run) error {
	r.ID, r.StartedAt = NewID(), now()
	_, err := s.db.Exec(`INSERT INTO runs(`+runCols+`) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.ID, r.TaskID, r.ProjectID, r.Attempt, r.Status, r.Stage, r.Branch, r.WorktreePath, r.BaseCommit,
		r.SessionID, r.Feedback, r.CostUSD, r.Turns, r.Error, r.DiffStat, r.StartedAt, r.FinishedAt)
	return err
}

// SaveRun guarda todos los campos mutables de la ejecución.
func (s *Store) SaveRun(r Run) error {
	_, err := s.db.Exec(`UPDATE runs SET status=?, stage=?, session_id=?, cost_usd=?, turns=?, error=?, diff_stat=?, finished_at=? WHERE id=?`,
		r.Status, r.Stage, r.SessionID, r.CostUSD, r.Turns, r.Error, r.DiffStat, r.FinishedAt, r.ID)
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
	return s.queryRuns(`WHERE status IN (?,?)`, RunRunning, RunTesting)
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

// ---------- Eventos ----------

// AppendEvent guarda un evento (append-only) y lo devuelve con su id.
func (s *Store) AppendEvent(run Run, typ, summary string, payload any) (Event, error) {
	raw := []byte("{}")
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return Event{}, err
		}
		raw = b
	}
	e := Event{RunID: run.ID, TaskID: run.TaskID, Type: typ, At: now(), Summary: summary, Payload: raw}
	res, err := s.db.Exec(`INSERT INTO events(run_id,task_id,project_id,type,at,summary,payload) VALUES(?,?,?,?,?,?,?)`,
		e.RunID, e.TaskID, run.ProjectID, e.Type, e.At, e.Summary, string(raw))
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
	rows, err := s.db.Query(`SELECT id,run_id,task_id,type,at,summary,payload FROM events `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Event{}
	for rows.Next() {
		var e Event
		var p string
		if err := rows.Scan(&e.ID, &e.RunID, &e.TaskID, &e.Type, &e.At, &e.Summary, &p); err != nil {
			return nil, err
		}
		e.Payload = json.RawMessage(p)
		out = append(out, e)
	}
	return out, rows.Err()
}
