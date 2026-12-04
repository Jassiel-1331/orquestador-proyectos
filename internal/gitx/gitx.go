// Package gitx agrupa las operaciones de git que usa Mission Control:
// worktrees aislados por tarea, diff contra la rama base y fusión.
package gitx

import (
	"context"
	"fmt"
	"os"
	"strings"

	"missioncontrol/internal/procx"
)

func run(ctx context.Context, dir string, args ...string) (string, error) {
	out, err := procx.Output(ctx, dir, "git", args...)
	return strings.TrimSpace(out), err
}

// TopLevel devuelve la raíz del repositorio que contiene dir.
func TopLevel(ctx context.Context, dir string) (string, error) {
	out, err := run(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("la carpeta no es un repositorio git")
	}
	return out, nil
}

// CurrentBranch devuelve la rama activa del repositorio (p. ej. "main" o "master").
// Funciona también en repos sin commits. Falla si HEAD está desacoplado: en ese caso
// no hay ninguna rama activa, y "HEAD" no es un nombre de rama válido para fusionar.
func CurrentBranch(ctx context.Context, repo string) (string, error) {
	out, err := run(ctx, repo, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil || out == "" {
		return "", fmt.Errorf("el repositorio no está en ninguna rama (HEAD desacoplado)")
	}
	return out, nil
}

// BranchExists indica si existe una rama local con ese nombre (y con al menos un commit).
func BranchExists(ctx context.Context, repo, name string) bool {
	if name == "" || name == "HEAD" {
		return false
	}
	_, err := run(ctx, repo, "show-ref", "--verify", "--quiet", "refs/heads/"+name)
	return err == nil
}

// ValidateBaseBranch comprueba que base sea una rama local real con commits.
func ValidateBaseBranch(ctx context.Context, repo, base string) error {
	if base == "" || base == "HEAD" {
		return fmt.Errorf("la rama base debe ser una rama (p. ej. main o master), no %q", base)
	}
	if !BranchExists(ctx, repo, base) {
		return fmt.Errorf("la rama %q no existe en el repositorio o aún no tiene commits", base)
	}
	return nil
}

// RevParse resuelve una referencia a su commit.
func RevParse(ctx context.Context, repo, ref string) (string, error) {
	out, err := run(ctx, repo, "rev-parse", "--verify", ref+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("la rama %q no existe o no tiene commits", ref)
	}
	return out, nil
}

// AddWorktree crea una rama nueva desde base en una carpeta aislada.
func AddWorktree(ctx context.Context, repo, path, branch, base string) error {
	_, err := run(ctx, repo, "worktree", "add", "-b", branch, path, base)
	return err
}

// RemoveWorktree elimina la carpeta del worktree y, si se pide, su rama.
func RemoveWorktree(ctx context.Context, repo, path, branch string, deleteBranch bool) error {
	if _, err := run(ctx, repo, "worktree", "remove", "--force", path); err != nil {
		// Si la carpeta ya no existe, limpiar el registro igualmente.
		os.RemoveAll(path)
		run(ctx, repo, "worktree", "prune")
	}
	if deleteBranch {
		run(ctx, repo, "branch", "-D", branch)
	}
	return nil
}

// stageAll prepara todos los cambios (incluidos archivos nuevos) para el diff.
func stageAll(ctx context.Context, wt string) error {
	_, err := run(ctx, wt, "add", "-A")
	return err
}

// DiffStat resume los cambios del worktree respecto al commit base.
func DiffStat(ctx context.Context, wt, base string) (string, error) {
	if err := stageAll(ctx, wt); err != nil {
		return "", err
	}
	return run(ctx, wt, "diff", "--cached", "--stat", base)
}

// ChangedFiles lista los archivos cambiados en el worktree respecto al commit base.
func ChangedFiles(ctx context.Context, wt, base string) ([]string, error) {
	if err := stageAll(ctx, wt); err != nil {
		return nil, err
	}
	out, err := run(ctx, wt, "diff", "--cached", "--name-only", base)
	if err != nil || out == "" {
		return []string{}, err
	}
	return strings.Split(out, "\n"), nil
}

// Diff devuelve el diff completo del worktree respecto al commit base.
func Diff(ctx context.Context, wt, base string) (string, error) {
	if err := stageAll(ctx, wt); err != nil {
		return "", err
	}
	out, err := procx.Output(ctx, wt, "git", "diff", "--cached", "--no-color", base)
	return out, err
}

// CommitAll confirma los cambios pendientes del worktree (si hay).
func CommitAll(ctx context.Context, wt, message string) error {
	if err := stageAll(ctx, wt); err != nil {
		return err
	}
	if st, _ := run(ctx, wt, "status", "--porcelain"); st == "" {
		return nil
	}
	_, err := run(ctx, wt, "commit", "-m", message)
	return err
}

// Merge fusiona branch en la rama base del repositorio principal.
// Exige que el repositorio tenga la rama base activa y sin cambios pendientes,
// para no mezclar el trabajo del agente con trabajo manual sin confirmar.
func Merge(ctx context.Context, repo, base, branch, message string) error {
	if base == "" || base == "HEAD" {
		return fmt.Errorf("la rama base del proyecto no es válida (%q); corrígela en Ajustes", base)
	}
	cur, err := CurrentBranch(ctx, repo)
	if err != nil {
		return fmt.Errorf("el repositorio no está en ninguna rama; haz checkout de %q para fusionar", base)
	}
	if cur != base {
		return fmt.Errorf("el repositorio está en la rama %q; cámbialo a %q para fusionar", cur, base)
	}
	if st, _ := run(ctx, repo, "status", "--porcelain", "--untracked-files=no"); st != "" {
		return fmt.Errorf("el repositorio tiene cambios sin confirmar; confírmalos o guárdalos antes de fusionar")
	}
	if _, err := run(ctx, repo, "merge", "--no-ff", "-m", message, branch); err != nil {
		run(ctx, repo, "merge", "--abort")
		return fmt.Errorf("conflicto al fusionar; se canceló la fusión: %w", err)
	}
	return nil
}
