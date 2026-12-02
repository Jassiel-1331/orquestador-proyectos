package runner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"missioncontrol/internal/procx"
	"missioncontrol/internal/store"
)

type nopEmitter struct{}

func (nopEmitter) Event(store.Event)                {}
func (nopEmitter) Changed(string, string, string) {}

// TestEndToEnd ejecuta el flujo completo con Claude Code real (modelo haiku):
// worktree → agente → pruebas → revisión → aprobar y fusionar.
// Consume cuota del plan, por eso solo corre con MC_E2E=1.
func TestEndToEnd(t *testing.T) {
	if os.Getenv("MC_E2E") != "1" {
		t.Skip("define MC_E2E=1 para ejecutar la prueba con Claude Code real")
	}
	ctx := context.Background()
	tmp := t.TempDir()
	repo := filepath.Join(tmp, "repo")
	os.MkdirAll(repo, 0o755)
	git := func(dir string, args ...string) string {
		out, err := procx.Output(ctx, dir, "git", args...)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(out)
	}
	git(repo, "init", "-q", "-b", "main")
	git(repo, "config", "user.email", "test@example.com")
	git(repo, "config", "user.name", "Test")
	os.WriteFile(filepath.Join(repo, "README.md"), []byte("# demo\n"), 0o644)
	git(repo, "add", ".")
	git(repo, "commit", "-q", "-m", "inicio")

	st, err := store.Open(filepath.Join(tmp, "mc.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	p := store.Project{Name: "demo", RepoPath: repo, BaseBranch: "main", TestCommand: `findstr /c:"hola" hola.txt`}
	if err := st.CreateProject(&p); err != nil {
		t.Fatal(err)
	}
	task := store.Task{ProjectID: p.ID, Title: "Crear hola.txt", Goal: "Crea un archivo hola.txt en la raíz con el texto: hola mundo"}
	st.CreateTask(&task)

	r := New(st, nopEmitter{}, tmp, Config{MaxTurns: 6, Model: "haiku"})
	run, err := r.StartTask(task.ID)
	if err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(4 * time.Minute)
	for {
		run, _ = st.GetRun(run.ID)
		if run.Status != store.RunRunning && run.Status != store.RunTesting {
			break
		}
		if time.Now().After(deadline) {
			r.Cancel(run.ID)
			t.Fatal("tiempo agotado")
		}
		time.Sleep(time.Second)
	}
	evs, _ := st.ListEvents(run.ID)
	for _, e := range evs {
		t.Logf("%s  %s", e.Type, e.Summary)
	}
	if run.Status != store.RunReview {
		t.Fatalf("estado = %s (%s)", run.Status, run.Error)
	}
	if run.SessionID == "" {
		t.Fatal("no se guardó la sesión")
	}
	diff, err := r.Diff(run.ID)
	if err != nil || !strings.Contains(diff, "hola") {
		t.Fatalf("diff inesperado: %v\n%s", err, diff)
	}
	if err := r.Approve(run.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(repo, "hola.txt")); err != nil {
		t.Fatal("hola.txt no llegó a la rama principal")
	}
	if _, err := os.Stat(run.WorktreePath); err == nil {
		t.Fatal("el worktree debía eliminarse")
	}
	tk, _ := st.GetTask(task.ID)
	if tk.Status != store.TaskCompleted {
		t.Fatalf("tarea = %s", tk.Status)
	}
}
