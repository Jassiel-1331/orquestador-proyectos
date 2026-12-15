package runner

import (
	"strings"
	"testing"

	"missioncontrol/internal/store"
)

func TestAgentCommitMessage(t *testing.T) {
	task := store.Task{ID: "t1", Title: "Crear hola.txt", Goal: "Crea hola.txt\ncon detalle"}
	run := store.Run{ID: "r1", Attempt: 2}
	p := store.Project{UsePlanner: true, UseReviewer: true, TestCommand: "go test ./..."}
	msg := agentCommitMessage(task, run, p)
	for _, want := range []string{
		"feat: Crear hola.txt\n\n",
		"(intento 2)",
		"Objetivo: Crea hola.txt\n",
		"Agent: RepoHive · programador\n",
		"Agent-Roles: planificador, programador, pruebas, revisor\n",
		"Task: t1\n", "Run: r1\n", "Attempt: 2\n",
		"Co-Authored-By: Claude <noreply@anthropic.com>\n",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("falta %q en:\n%s", want, msg)
		}
	}
	if strings.Contains(msg, "con detalle") {
		t.Error("el objetivo debe resumirse a su primera línea")
	}
	if got := teamRoles(store.Project{}); got != "programador" {
		t.Errorf("roles mínimos: %q", got)
	}
}

func TestMergeMessage(t *testing.T) {
	task := store.Task{ID: "t1", Title: "Crear hola.txt"}
	msg := mergeMessage(task, store.Run{ID: "r1", Attempt: 1}, "Ana")
	if !strings.HasPrefix(msg, mergeSubject(task)+"\n\n") {
		t.Fatalf("el asunto debe ser %q para que FindMerge lo encuentre:\n%s", mergeSubject(task), msg)
	}
	if !strings.Contains(msg, "Approved-by: Ana\n") || !strings.Contains(msg, "Task: t1\n") {
		t.Fatalf("faltan trailers:\n%s", msg)
	}
}

// RN-09: la nota dice qué acciones le faltaron al programador y, si el proyecto no le da
// internet, cómo activarlo.
func TestDeniedNote(t *testing.T) {
	n := deniedNote([]string{"WebFetch · https://es.wikipedia.org"}, false)
	if !strings.Contains(n, "WebFetch · https://es.wikipedia.org") || !strings.Contains(n, "Permitir internet al programador") {
		t.Fatalf("sin internet: %s", n)
	}
	if n := deniedNote([]string{"Bash · curl x"}, true); strings.Contains(n, "Permitir internet") || !strings.Contains(n, "curl") {
		t.Fatalf("con internet: %s", n)
	}
}
