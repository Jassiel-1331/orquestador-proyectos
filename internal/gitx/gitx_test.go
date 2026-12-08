package gitx

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"missioncontrol/internal/procx"
)

func TestBranchDetection(t *testing.T) {
	ctx := context.Background()
	repo := t.TempDir()
	git := func(args ...string) string {
		out, err := procx.Output(ctx, repo, "git", args...)
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return out
	}
	git("init", "-q", "-b", "master")
	git("config", "user.email", "t@e.com")
	git("config", "user.name", "T")

	// Repo sin commits: la rama activa existe de nombre, pero aún no sirve como base.
	if b, err := CurrentBranch(ctx, repo); err != nil || b != "master" {
		t.Fatalf("sin commits: rama = %q, %v", b, err)
	}
	if err := ValidateBaseBranch(ctx, repo, "master"); err == nil {
		t.Fatal("una rama sin commits no debería validarse")
	}

	os.WriteFile(filepath.Join(repo, "a.txt"), []byte("a"), 0o644)
	git("add", ".")
	git("commit", "-q", "-m", "a")
	if err := ValidateBaseBranch(ctx, repo, "master"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateBaseBranch(ctx, repo, "HEAD"); err == nil {
		t.Fatal("HEAD no debe aceptarse como rama base")
	}

	// Exclusión local: node_modules no aparece como cambio y no se duplica la línea.
	os.MkdirAll(filepath.Join(repo, "node_modules", "x"), 0o755)
	os.WriteFile(filepath.Join(repo, "node_modules", "x", "i.js"), []byte("x"), 0o644)
	for i := 0; i < 2; i++ {
		if err := ExcludeLocally(ctx, repo, "node_modules/"); err != nil {
			t.Fatal(err)
		}
	}
	if st := git("status", "--porcelain"); st != "" {
		t.Fatalf("node_modules debería estar excluido: %q", st)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, ".git", "info", "exclude")); strings.Count(string(b), "node_modules/") != 1 {
		t.Fatalf("exclude: %q", b)
	}

	// HEAD desacoplado: no hay rama activa.
	git("checkout", "-q", "--detach")
	if b, err := CurrentBranch(ctx, repo); err == nil {
		t.Fatalf("desacoplado: se esperaba error, rama = %q", b)
	}
	if err := Merge(ctx, repo, "HEAD", "x", "m"); err == nil {
		t.Fatal("fusionar con base HEAD debe fallar con un mensaje claro")
	}
}

func TestMergeResult(t *testing.T) {
	ctx := context.Background()
	repo := t.TempDir()
	git := func(args ...string) string {
		out, err := procx.Output(ctx, repo, "git", args...)
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(out)
	}
	git("init", "-q", "-b", "master")
	git("config", "user.email", "t@e.com")
	git("config", "user.name", "T")
	os.WriteFile(filepath.Join(repo, "a.txt"), []byte("uno\ndos\n"), 0o644)
	git("add", ".")
	git("commit", "-q", "-m", "base")
	base := git("rev-parse", "HEAD")

	wt := filepath.Join(t.TempDir(), "wt")
	if err := AddWorktree(ctx, repo, wt, "mc/x", base); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(wt, "a.txt"), []byte("uno\nDOS\ntres\n"), 0o644)
	os.WriteFile(filepath.Join(wt, "b.txt"), []byte("nuevo\n"), 0o644)
	if err := CommitAllAs(ctx, wt, AgentIdentity, "trabajo\n\nAgent: Mission Control · programador\nTask: t1\nAttempt: 1\n"); err != nil {
		t.Fatal(err)
	}
	// El autor es el agente; el committer, la persona configurada en git.
	if who := strings.TrimSpace(git("-C", wt, "log", "-1", "--format=%an <%ae>|%cn")); who != AgentIdentity.String()+"|T" {
		t.Fatalf("autor|committer del trabajo: %q", who)
	}
	tr, err := Trailers(ctx, wt, "HEAD")
	if err != nil || tr["Agent"] != "Mission Control · programador" || tr["Task"] != "t1" || tr["Attempt"] != "1" {
		t.Fatalf("trailers: %v %v", tr, err)
	}
	files, err := FileStats(ctx, wt, base, "HEAD")
	if err != nil || len(files) != 2 {
		t.Fatalf("archivos: %+v %v", files, err)
	}
	if files[0].Path != "a.txt" || files[0].Status != "M" || files[0].Added != 2 || files[0].Deleted != 1 {
		t.Fatalf("a.txt: %+v", files[0])
	}
	if files[1].Path != "b.txt" || files[1].Status != "A" || files[1].Added != 1 {
		t.Fatalf("b.txt: %+v", files[1])
	}

	if err := Merge(ctx, repo, "master", "mc/x", "fusión"); err != nil {
		t.Fatal(err)
	}
	merge := git("rev-parse", "HEAD")
	if who := git("log", "-1", "--format=%an", merge); who != "T" {
		t.Fatalf("la fusión debe firmarla la persona: %q", who)
	}
	RemoveWorktree(ctx, repo, wt, "mc/x", true)
	diff, err := DiffRange(ctx, repo, base, merge+"^2")
	if err != nil || !strings.Contains(diff, "+tres") || !strings.Contains(diff, "b.txt") {
		t.Fatalf("diff tras fusionar: %v\n%s", err, diff)
	}
}
