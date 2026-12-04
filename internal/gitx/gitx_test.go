package gitx

import (
	"context"
	"os"
	"path/filepath"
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

	// HEAD desacoplado: no hay rama activa.
	git("checkout", "-q", "--detach")
	if b, err := CurrentBranch(ctx, repo); err == nil {
		t.Fatalf("desacoplado: se esperaba error, rama = %q", b)
	}
	if err := Merge(ctx, repo, "HEAD", "x", "m"); err == nil {
		t.Fatal("fusionar con base HEAD debe fallar con un mensaje claro")
	}
}
