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

func (nopEmitter) Event(store.Event)              {}
func (nopEmitter) Changed(string, string, string) {}

// TestEndToEnd ejecuta el flujo completo del equipo con Claude Code real (modelo haiku):
// planificador → programador → pruebas → revisor → humano; luego el humano devuelve
// el trabajo con comentarios, el equipo corrige y finalmente se aprueba y fusiona.
// Consume cuota del plan, por eso solo corre con MC_E2E=1.
func TestEndToEnd(t *testing.T) {
	if os.Getenv("MC_E2E") != "1" {
		t.Skip("define MC_E2E=1 para ejecutar la prueba con Claude Code real")
	}
	ctx := context.Background()
	tmp := t.TempDir()
	repo := filepath.Join(tmp, "repo")
	os.MkdirAll(repo, 0o755)
	git := func(dir string, args ...string) {
		if _, err := procx.Output(ctx, dir, "git", args...); err != nil {
			t.Fatal(err)
		}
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
	p := store.Project{Name: "demo", RepoPath: repo, BaseBranch: "main", TestCommand: `findstr /c:"hola mundo" hola.txt`,
		UsePlanner: true, UseReviewer: true, MaxFixes: 1}
	if err := st.CreateProject(&p); err != nil {
		t.Fatal(err)
	}
	task := store.Task{ProjectID: p.ID, Title: "Crear hola.txt", Goal: "Crea un archivo hola.txt en la raíz con el texto: hola mundo",
		Acceptance: "- hola.txt existe y contiene 'hola mundo'"}
	st.CreateTask(&task)

	r := New(st, nopEmitter{}, tmp, Config{MaxTurns: 8, Model: "haiku"})
	wait := func(runID string) store.Run {
		deadline := time.Now().Add(6 * time.Minute)
		for {
			run, _ := st.GetRun(runID)
			if run.Status != store.RunRunning {
				return run
			}
			if time.Now().After(deadline) {
				r.Cancel(runID)
				t.Fatal("tiempo agotado")
			}
			time.Sleep(time.Second)
		}
	}
	logSteps := func(runID string) []store.Step {
		steps, _ := st.ListSteps(runID)
		for _, s := range steps {
			t.Logf("#%d %-9s %-9s %s", s.Seq, s.Role, s.Status, s.Summary)
		}
		return steps
	}

	run, err := r.StartTask(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	run = wait(run.ID)
	steps := logSteps(run.ID)
	if run.Status != store.RunReview {
		t.Fatalf("estado = %s (%s)", run.Status, run.Error)
	}
	roles := []string{}
	for _, s := range steps {
		roles = append(roles, s.Role)
	}
	if !strings.HasPrefix(strings.Join(roles, ","), "plan,implement,test") || roles[len(roles)-1] != "human" {
		t.Fatalf("recorrido inesperado: %v", roles)
	}

	// El humano devuelve el trabajo: el programador continúa su sesión.
	if _, err := r.ReturnRun(run.ID, "Agrega también adios.txt con el texto: adios"); err != nil {
		t.Fatal(err)
	}
	run = wait(run.ID)
	logSteps(run.ID)
	if run.Status != store.RunReview {
		t.Fatalf("tras devolver: estado = %s (%s)", run.Status, run.Error)
	}
	diff, err := r.Diff(run.ID)
	if err != nil || !strings.Contains(diff, "adios") {
		t.Fatalf("la corrección no llegó al diff: %v", err)
	}
	if err := r.Approve(run.ID); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"hola.txt", "adios.txt"} {
		if _, err := os.Stat(filepath.Join(repo, f)); err != nil {
			t.Fatalf("%s no llegó a la rama principal", f)
		}
	}
	t.Logf("costo estimado total: US$%.3f", run.CostUSD)
}
