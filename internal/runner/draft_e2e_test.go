package runner

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"missioncontrol/internal/procx"
	"missioncontrol/internal/store"
)

// TestDraftFromDocument pide a Claude real (haiku) que convierta un documento de
// requisitos en tareas. Solo corre con MC_E2E=1.
func TestDraftFromDocument(t *testing.T) {
	if os.Getenv("MC_E2E") != "1" {
		t.Skip("define MC_E2E=1 para ejecutar la prueba con Claude Code real")
	}
	ctx := context.Background()
	tmp := t.TempDir()
	repo := filepath.Join(tmp, "repo")
	os.MkdirAll(repo, 0o755)
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.email", "t@e.com"}, {"config", "user.name", "T"}} {
		procx.Output(ctx, repo, "git", args...)
	}
	os.WriteFile(filepath.Join(repo, "index.html"), []byte("<h1>Cine</h1>\n"), 0o644)
	procx.Output(ctx, repo, "git", "add", ".")
	procx.Output(ctx, repo, "git", "commit", "-q", "-m", "inicio")

	docs := filepath.Join(tmp, "docs con espacios")
	os.MkdirAll(docs, 0o755)
	doc := filepath.Join(docs, "requisitos.md")
	os.WriteFile(doc, []byte("# Requisitos página de cine\n\n1. Mostrar una cartelera con 3 películas (título, horario).\n"+
		"2. Añadir un pie de página con la dirección del cine.\n"), 0o644)

	st, err := store.Open(filepath.Join(tmp, "mc.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	p := store.Project{Name: "cine", RepoPath: repo, BaseBranch: "main", Model: "haiku"}
	st.CreateProject(&p)

	r := New(st, nopEmitter{}, tmp, Config{})
	res, err := r.DraftFromDocument(p.ID, doc, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range res.Tasks {
		t.Logf("· %s\n  %s\n  %s", d.Title, d.Goal, d.Acceptance)
	}
	t.Logf("notas: %s · US$%.3f", res.Notes, res.CostUSD)
	if len(res.Tasks) == 0 {
		t.Fatal("sin tareas")
	}
}
