package projectx

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"missioncontrol/internal/gitx"
)

// DefaultGitignore evita que el commit inicial incluya dependencias, compilados o secretos.
const DefaultGitignore = `# Creado por Mission Control
node_modules/
dist/
build/
.next/
out/
coverage/
__pycache__/
*.pyc
.venv/
venv/
target/
bin/
obj/
*.log
.DS_Store
Thumbs.db

# Secretos y configuración local
.env
.env.*
!.env.example
*.pem
*.key
`

// RepoState describe en qué punto está una carpeta respecto a git.
type RepoState struct {
	Root       string `json:"root"`       // raíz del repositorio (o la carpeta, si aún no lo es)
	IsRepo     bool   `json:"isRepo"`     // ya es un repositorio git
	HasCommits bool   `json:"hasCommits"` // tiene al menos un commit en la rama activa
	Branch     string `json:"branch"`     // rama activa ("" si HEAD está desacoplado)
}

// Inspect averigua el estado git de dir sin modificar nada.
func Inspect(ctx context.Context, dir string) (RepoState, error) {
	dir = filepath.Clean(dir)
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return RepoState{}, fmt.Errorf("la carpeta %q no existe", dir)
	}
	root, err := gitx.TopLevel(ctx, dir)
	if err != nil {
		return RepoState{Root: dir}, nil
	}
	root = filepath.Clean(root)
	st := RepoState{Root: root, IsRepo: true, HasCommits: gitx.HasCommits(ctx, root)}
	st.Branch, _ = gitx.CurrentBranch(ctx, root)
	return st, nil
}

// Prepare deja dir listo para Mission Control: repositorio git con rama activa y un
// commit inicial. Si ya lo está, no toca nada. Devuelve la rama base resultante.
// Antes del commit inicial crea un .gitignore básico si no existe, para no confirmar
// node_modules, compilados ni archivos .env.
func Prepare(ctx context.Context, dir string) (RepoState, error) {
	st, err := Inspect(ctx, dir)
	if err != nil {
		return st, err
	}
	if st.IsRepo && st.HasCommits {
		if st.Branch == "" {
			return st, errors.New("el repositorio no está en ninguna rama (HEAD desacoplado); haz checkout de una rama")
		}
		return st, nil
	}
	if !st.IsRepo {
		if err := gitx.Init(ctx, st.Root, "main"); err != nil {
			return st, err
		}
	}
	gi := filepath.Join(st.Root, ".gitignore")
	if _, err := os.Stat(gi); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(gi, []byte(DefaultGitignore), 0o644); err != nil {
			return st, err
		}
	}
	if err := gitx.CommitEverything(ctx, st.Root, "Inicio del proyecto (Mission Control)"); err != nil {
		return st, err
	}
	return Inspect(ctx, st.Root)
}

var unsafeName = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)

// FolderName convierte un nombre de proyecto en un nombre de carpeta válido en Windows.
func FolderName(name string) string {
	n := strings.TrimSpace(unsafeName.ReplaceAllString(name, ""))
	n = strings.TrimRight(n, ". ")
	return n
}

// Scaffold crea la carpeta de un proyecto nuevo con un README que describe el objetivo
// y la prepara como repositorio. Falla si la carpeta existe y no está vacía.
func Scaffold(ctx context.Context, parent, name, description string) (RepoState, error) {
	folder := FolderName(name)
	if folder == "" {
		return RepoState{}, errors.New("el proyecto necesita un nombre")
	}
	if fi, err := os.Stat(parent); err != nil || !fi.IsDir() {
		return RepoState{}, fmt.Errorf("la carpeta %q no existe", parent)
	}
	dir := filepath.Join(parent, folder)
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
		return RepoState{}, fmt.Errorf("ya existe una carpeta %q con archivos; elige otro nombre o regístrala como proyecto existente", dir)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return RepoState{}, err
	}
	readme := "# " + strings.TrimSpace(name) + "\n"
	if d := strings.TrimSpace(description); d != "" {
		readme += "\n" + d + "\n"
	}
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte(readme), 0o644); err != nil {
		return RepoState{}, err
	}
	return Prepare(ctx, dir)
}
