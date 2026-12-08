// Package gitx agrupa las operaciones de git que usa Mission Control:
// worktrees aislados por tarea, diff contra la rama base y fusión.
package gitx

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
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

// Init crea un repositorio nuevo en dir con la rama inicial indicada.
func Init(ctx context.Context, dir, branch string) error {
	if _, err := run(ctx, dir, "init", "-q", "-b", branch); err != nil {
		return fmt.Errorf("no se pudo inicializar git: %w", err)
	}
	return nil
}

// HasCommits indica si la rama activa ya tiene al menos un commit.
func HasCommits(ctx context.Context, repo string) bool {
	_, err := run(ctx, repo, "rev-parse", "--verify", "--quiet", "HEAD^{commit}")
	return err == nil
}

// identityArgs añade un autor genérico si git no tiene nombre o correo configurados,
// para que el primer commit no falle en equipos recién instalados.
func identityArgs(ctx context.Context, repo string) []string {
	var args []string
	if n, _ := run(ctx, repo, "config", "user.name"); n == "" {
		args = append(args, "-c", "user.name=Mission Control")
	}
	if e, _ := run(ctx, repo, "config", "user.email"); e == "" {
		args = append(args, "-c", "user.email=missioncontrol@localhost")
	}
	return args
}

// UserName devuelve el nombre configurado en git para repo ("Mission Control" si falta).
func UserName(ctx context.Context, repo string) string {
	if n, _ := run(ctx, repo, "config", "user.name"); n != "" {
		return n
	}
	return "Mission Control"
}

// CommitEverything confirma todos los archivos (respetando .gitignore). Se usa para
// el commit inicial de un repositorio que Mission Control prepara.
func CommitEverything(ctx context.Context, repo, message string) error {
	if err := stageAll(ctx, repo); err != nil {
		return err
	}
	args := append(identityArgs(ctx, repo), "commit", "-q", "--allow-empty", "-m", message)
	if _, err := run(ctx, repo, args...); err != nil {
		return fmt.Errorf("no se pudo hacer el commit inicial: %w", err)
	}
	return nil
}

// ExcludeLocally añade pattern a .git/info/exclude (compartido por todos los worktrees
// y nunca confirmado). Evita que, p. ej., node_modules instalado para una vista previa
// acabe en el diff del equipo si el proyecto no tiene .gitignore.
func ExcludeLocally(ctx context.Context, repo, pattern string) error {
	common, err := run(ctx, repo, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return err
	}
	file := filepath.Join(common, "info", "exclude")
	cur, _ := os.ReadFile(file)
	for _, l := range strings.Split(string(cur), "\n") {
		if strings.TrimSpace(l) == pattern {
			return nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	prefix := ""
	if len(cur) > 0 && !strings.HasSuffix(string(cur), "\n") {
		prefix = "\n"
	}
	_, err = f.WriteString(prefix + pattern + "\n")
	return err
}

// FileStat resume un archivo cambiado entre dos commits.
type FileStat struct {
	Path    string `json:"path"`
	Status  string `json:"status"` // A (nuevo), M (modificado), D (borrado)
	Added   int    `json:"added"`
	Deleted int    `json:"deleted"`
	Binary  bool   `json:"binary"`
}

// FileStats lista los archivos que cambian de from a to, con líneas añadidas y quitadas.
func FileStats(ctx context.Context, dir, from, to string) ([]FileStat, error) {
	ns, err := run(ctx, dir, "diff", "--no-renames", "--name-status", from, to)
	if err != nil {
		return nil, err
	}
	out := []FileStat{}
	idx := map[string]int{}
	for _, l := range strings.Split(ns, "\n") {
		parts := strings.SplitN(l, "\t", 2)
		if len(parts) != 2 {
			continue
		}
		idx[parts[1]] = len(out)
		out = append(out, FileStat{Path: parts[1], Status: parts[0][:1]})
	}
	num, err := run(ctx, dir, "diff", "--no-renames", "--numstat", from, to)
	if err != nil {
		return out, nil
	}
	for _, l := range strings.Split(num, "\n") {
		parts := strings.SplitN(l, "\t", 3)
		if len(parts) != 3 {
			continue
		}
		i, ok := idx[parts[2]]
		if !ok {
			continue
		}
		if parts[0] == "-" {
			out[i].Binary = true
			continue
		}
		fmt.Sscan(parts[0], &out[i].Added)
		fmt.Sscan(parts[1], &out[i].Deleted)
	}
	return out, nil
}

// FindMerge busca el commit de fusión más reciente cuyo mensaje es exactamente message.
func FindMerge(ctx context.Context, repo, message string) (string, error) {
	out, err := run(ctx, repo, "log", "--merges", "--format=%H%x09%s", "-n", "200")
	if err != nil {
		return "", err
	}
	for _, l := range strings.Split(out, "\n") {
		if h, s, ok := strings.Cut(l, "\t"); ok && s == message {
			return h, nil
		}
	}
	return "", fmt.Errorf("no se encontró la fusión %q", message)
}

// DiffRange devuelve el diff completo entre dos commits del repositorio.
func DiffRange(ctx context.Context, repo, from, to string) (string, error) {
	return procx.Output(ctx, repo, "git", "diff", "--no-color", from, to)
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

// Identity es un autor de commits de git.
type Identity struct {
	Name  string
	Email string
}

func (i Identity) String() string { return i.Name + " <" + i.Email + ">" }

// AgentIdentity firma los commits con el trabajo del equipo de agentes, para que en el
// historial se distingan de los de la persona (que firma la fusión al aprobar).
var AgentIdentity = Identity{Name: "Mission Control · agente programador", Email: "agente@missioncontrol.local"}

// CommitAll confirma los cambios pendientes del worktree (si hay).
func CommitAll(ctx context.Context, wt, message string) error {
	return CommitAllAs(ctx, wt, Identity{}, message)
}

// CommitAllAs confirma los cambios pendientes del worktree con author como autor.
// El committer sigue siendo la identidad configurada en git (o una genérica si falta).
// Con author vacío, autor y committer son la identidad configurada.
func CommitAllAs(ctx context.Context, wt string, author Identity, message string) error {
	if err := stageAll(ctx, wt); err != nil {
		return err
	}
	if st, _ := run(ctx, wt, "status", "--porcelain"); st == "" {
		return nil
	}
	args := append(identityArgs(ctx, wt), "commit", "-q", "-m", message)
	if author.Name != "" {
		args = append(args, "--author", author.String())
	}
	_, err := run(ctx, wt, args...)
	return err
}

// Trailers devuelve los trailers (Clave: valor) del mensaje del commit ref.
func Trailers(ctx context.Context, repo, ref string) (map[string]string, error) {
	out, err := run(ctx, repo, "log", "-1", "--format=%(trailers:only,unfold)", ref)
	if err != nil {
		return nil, err
	}
	t := map[string]string{}
	for _, l := range strings.Split(out, "\n") {
		if k, v, ok := strings.Cut(l, ":"); ok {
			t[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return t, nil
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
	args := append(identityArgs(ctx, repo), "merge", "--no-ff", "-m", message, branch)
	if _, err := run(ctx, repo, args...); err != nil {
		run(ctx, repo, "merge", "--abort")
		return fmt.Errorf("conflicto al fusionar; se canceló la fusión: %w", err)
	}
	return nil
}
