package projectx

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDetectNodeInSubfolder(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "notas.txt"), "x")
	write(t, filepath.Join(root, "cineapp", "package.json"),
		`{"scripts":{"dev":"vite","test":"echo \"Error: no test specified\" && exit 1"},"dependencies":{"react":"18"},"devDependencies":{"vite":"5"}}`)

	d := Detect(root)
	if d.Dir != "cineapp" || d.Stack != "React · Vite" {
		t.Fatalf("detección: %+v", d)
	}
	if d.RunCommand != "cd cineapp && npm run dev" {
		t.Fatalf("run: %q", d.RunCommand)
	}
	if d.TestCommand != "" {
		t.Fatalf("el test por defecto de npm no debe proponerse: %q", d.TestCommand)
	}
	if d.InstallCommand != "npm install --prefix cineapp" {
		t.Fatalf("install: %q", d.InstallCommand)
	}
}

func TestDetectStaticAndEmpty(t *testing.T) {
	if d := Detect(t.TempDir()); !d.Empty {
		t.Fatalf("carpeta vacía: %+v", d)
	}
	root := t.TempDir()
	write(t, filepath.Join(root, "index.html"), "<h1>hola</h1>")
	if d := Detect(root); !d.Static || d.RunCommand != "" {
		t.Fatalf("estático: %+v", d)
	}
}

func TestPrepareFolderWithoutGit(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "index.html"), "<h1>hola</h1>")
	write(t, filepath.Join(dir, ".env"), "SECRETO=1")

	st, err := Prepare(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !st.IsRepo || !st.HasCommits || st.Branch != "main" {
		t.Fatalf("estado: %+v", st)
	}
	if _, err := os.Stat(filepath.Join(dir, ".gitignore")); err != nil {
		t.Fatal("debe crear .gitignore")
	}
	// .env no debe quedar confirmado.
	out, _ := gitOut(ctx, dir, "ls-files")
	if strings.Contains(out, ".env") || !strings.Contains(out, "index.html") {
		t.Fatalf("archivos confirmados: %q", out)
	}
	// Una segunda vez no hace nada.
	if _, err := Prepare(ctx, dir); err != nil {
		t.Fatal(err)
	}
	if n, _ := gitOut(ctx, dir, "rev-list", "--count", "HEAD"); strings.TrimSpace(n) != "1" {
		t.Fatalf("commits: %q", n)
	}
}

func TestScaffold(t *testing.T) {
	ctx := context.Background()
	parent := t.TempDir()
	st, err := Scaffold(ctx, parent, "Mi app: cine?", "Una cartelera")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(st.Root) != "Mi app cine" || st.Branch != "main" || !st.HasCommits {
		t.Fatalf("scaffold: %+v", st)
	}
	b, _ := os.ReadFile(filepath.Join(st.Root, "README.md"))
	if !strings.Contains(string(b), "Una cartelera") {
		t.Fatalf("README: %q", b)
	}
	if _, err := Scaffold(ctx, parent, "Mi app: cine?", ""); err == nil {
		t.Fatal("no debe sobrescribir una carpeta con archivos")
	}
}
