// Package skills busca las skills de Claude Code que el equipo puede usar y
// prepara las del catálogo para una ejecución.
//
// Fuentes, de más cercana a más lejana:
//   - proyecto: <repo>/.claude/skills/<skill>/SKILL.md (viajan con el repositorio);
//   - personal: ~/.claude/skills/… (instaladas por la persona);
//   - catálogo: plugins de los marketplaces descargados en ~/.claude/plugins/marketplaces,
//     que no están instalados. Mission Control copia solo la carpeta de la skill elegida a
//     un plugin temporal y lo carga con --plugin-dir: no instala nada, no toca el
//     repositorio y no trae hooks ni servidores del plugin original.
//
// Claude Code ya ofrece a sus agentes las skills del proyecto y las personales;
// las del catálogo solo existen para el agente si Mission Control las carga.
package skills

import (
	"bufio"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// Fuentes de una skill.
const (
	SourceProject  = "proyecto"
	SourcePersonal = "personal"
	SourceCatalog  = "catalogo"
)

// Modos de uso por proyecto (columna projects.skills).
const (
	ModeCatalog   = "catalogo"   // instaladas y, si la tarea lo pide, del catálogo
	ModeInstalled = "instaladas" // solo las instaladas
	ModeOff       = "no"         // ninguna skill
)

// PluginName es el plugin temporal con las skills del catálogo de una ejecución;
// el agente las invoca como "mc-catalogo:<skill>".
const PluginName = "mc-catalogo"

// Skill describe una skill encontrada.
type Skill struct {
	ID          string `json:"id"`          // cómo pedirla: nombre (instaladas) o plugin:nombre (catálogo)
	Name        string `json:"name"`        // nombre de la skill
	Description string `json:"description"` // para qué sirve, según su autor
	Source      string `json:"source"`      // proyecto | personal | catalogo
	Origin      string `json:"origin"`      // plugin y marketplace de origen (catálogo)
	Dir         string `json:"-"`           // carpeta con SKILL.md
}

// Inventory reúne las skills encontradas para un proyecto.
type Inventory struct {
	Installed []Skill `json:"installed"` // proyecto y personales
	Catalog   []Skill `json:"catalog"`   // disponibles para cargar en una ejecución
}

// Discover busca las skills de un repositorio y de la carpeta de Claude Code de la
// persona (claudeHome, normalmente ~/.claude). Las carpetas que no existen se ignoran.
func Discover(repo, claudeHome string) Inventory {
	var inv Inventory
	seen := map[string]bool{}
	add := func(list *[]Skill, s Skill) {
		key := strings.ToLower(s.Name)
		if seen[key] {
			return
		}
		seen[key] = true
		*list = append(*list, s)
	}
	if repo != "" {
		for _, s := range scan(filepath.Join(repo, ".claude", "skills"), 1) {
			s.Source, s.ID = SourceProject, s.Name
			add(&inv.Installed, s)
		}
	}
	if claudeHome != "" {
		// Las personales pueden estar agrupadas (p. ej. skills/synced/<id>/<skill>).
		for _, s := range scan(filepath.Join(claudeHome, "skills"), 3) {
			s.Source, s.ID = SourcePersonal, s.Name
			add(&inv.Installed, s)
		}
		mk := filepath.Join(claudeHome, "plugins", "marketplaces")
		markets, _ := os.ReadDir(mk)
		for _, m := range markets {
			if !m.IsDir() || hidden(m.Name()) {
				continue
			}
			for _, group := range []string{"plugins", "external_plugins"} {
				plugins, _ := os.ReadDir(filepath.Join(mk, m.Name(), group))
				for _, p := range plugins {
					if !p.IsDir() || hidden(p.Name()) {
						continue
					}
					for _, s := range scan(filepath.Join(mk, m.Name(), group, p.Name(), "skills"), 1) {
						s.Source = SourceCatalog
						s.ID = p.Name() + ":" + s.Name
						s.Origin = p.Name() + " · " + m.Name()
						add(&inv.Catalog, s)
					}
				}
			}
		}
	}
	sort.Slice(inv.Installed, func(i, j int) bool { return inv.Installed[i].Name < inv.Installed[j].Name })
	sort.Slice(inv.Catalog, func(i, j int) bool { return inv.Catalog[i].ID < inv.Catalog[j].ID })
	return inv
}

// scan devuelve las skills bajo root hasta depth niveles. Una carpeta con SKILL.md es
// una skill: no se buscan otras dentro de ella.
func scan(root string, depth int) []Skill {
	var out []Skill
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	for _, e := range entries {
		if !e.IsDir() || hidden(e.Name()) {
			continue
		}
		dir := filepath.Join(root, e.Name())
		if name, desc, ok := readSkill(filepath.Join(dir, "SKILL.md")); ok {
			if name == "" {
				name = e.Name()
			}
			out = append(out, Skill{Name: name, Description: desc, Dir: dir})
			continue
		}
		if depth > 1 {
			out = append(out, scan(dir, depth-1)...)
		}
	}
	return out
}

func hidden(name string) bool { return strings.HasPrefix(name, ".") }

// readSkill lee name y description del encabezado YAML de un SKILL.md.
func readSkill(path string) (name, desc string, ok bool) {
	f, err := os.Open(path)
	if err != nil {
		return "", "", false
	}
	defer f.Close()
	sc := bufio.NewScanner(io.LimitReader(f, 64*1024))
	sc.Buffer(make([]byte, 64*1024), 64*1024)
	if !sc.Scan() || strings.TrimSpace(sc.Text()) != "---" {
		return "", "", true // sin encabezado: el nombre será el de la carpeta
	}
	key := ""
	var block []string
	flush := func() {
		if key == "description" && desc == "" {
			desc = strings.Join(block, " ")
		}
		key, block = "", nil
	}
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "---" {
			break
		}
		// Continuación de un valor en varias líneas (description: | o >).
		if key != "" && (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) {
			block = append(block, strings.TrimSpace(line))
			continue
		}
		flush()
		k, v, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		k, v = strings.TrimSpace(k), unquote(strings.TrimSpace(v))
		switch k {
		case "name":
			name = v
		case "description":
			if v == "|" || v == ">" || v == "|-" || v == ">-" || v == "" {
				key = "description"
			} else {
				desc = v
			}
		}
	}
	flush()
	return name, strings.Join(strings.Fields(desc), " "), true
}

func unquote(s string) string {
	if len(s) >= 2 && (s[0] == '"' && s[len(s)-1] == '"' || s[0] == '\'' && s[len(s)-1] == '\'') {
		return s[1 : len(s)-1]
	}
	return s
}

// ---------- relevancia ----------

// Equivalencias para que una tarea en español encuentre skills descritas en inglés.
var synonyms = map[string][]string{
	"diseno":        {"design", "frontend", "ui", "visual"},
	"interfaz":      {"frontend", "ui", "interface", "design"},
	"pantalla":      {"frontend", "ui", "screen"},
	"web":           {"frontend", "html", "web"},
	"estilo":        {"style", "styling", "design", "theme"},
	"tema":          {"theme"},
	"pruebas":       {"test", "testing"},
	"prueba":        {"test", "testing"},
	"documento":     {"document", "docx", "pdf"},
	"word":          {"docx"},
	"pdf":           {"pdf"},
	"presentacion":  {"presentation", "slides", "pptx"},
	"diapositivas":  {"slides", "pptx", "presentation"},
	"hoja":          {"spreadsheet", "xlsx"},
	"excel":         {"xlsx", "spreadsheet"},
	"grafico":       {"chart", "dataviz", "visualization"},
	"graficos":      {"chart", "dataviz", "visualization"},
	"seguridad":     {"security"},
	"revision":      {"review"},
	"servidor":      {"server", "mcp"},
	"documentacion": {"docs", "documentation", "readme"},
}

// Rank ordena las skills por relevancia para el texto (tarea y criterios) y
// devuelve como mucho n. Las que no coinciden en nada quedan al final, en orden.
func Rank(list []Skill, text string, n int) []Skill {
	want := map[string]bool{}
	for _, w := range words(text) {
		want[w] = true
		for _, s := range synonyms[w] {
			want[s] = true
		}
	}
	type scored struct {
		s Skill
		n int
	}
	all := make([]scored, len(list))
	for i, s := range list {
		score := 0
		for _, w := range words(s.Name) {
			if want[w] {
				score += 3
			}
		}
		for _, w := range words(s.Description) {
			if want[w] {
				score++
			}
		}
		all[i] = scored{s, score}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].n > all[j].n })
	out := make([]Skill, 0, min(n, len(all)))
	for _, x := range all {
		if len(out) == n {
			break
		}
		out = append(out, x.s)
	}
	return out
}

// words normaliza el texto: minúsculas, sin acentos, palabras de 3 letras o más.
func words(s string) []string {
	s = accents.Replace(strings.ToLower(s))
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.Is(unicode.Mn, r):
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
		default:
			b.WriteRune(' ')
		}
	}
	var out []string
	for _, w := range strings.Fields(b.String()) {
		if len(w) >= 3 {
			out = append(out, w)
		}
	}
	return out
}

// ---------- catálogo en una ejecución ----------

// maxSkillBytes limita lo que se copia de una skill del catálogo.
const maxSkillBytes = 8 << 20

// Prepare crea en dir un plugin temporal con las skills del catálogo elegidas y
// devuelve su carpeta (para --plugin-dir) y el nombre con que el agente invoca cada
// una (id del catálogo → "mc-catalogo:<skill>"). Sin skills del catálogo no crea nada.
func Prepare(dir string, chosen []Skill) (string, map[string]string, error) {
	ids := map[string]string{}
	var cat []Skill
	for _, s := range chosen {
		if s.Source == SourceCatalog && s.Dir != "" {
			cat = append(cat, s)
		}
	}
	if len(cat) == 0 {
		return "", ids, nil
	}
	root := filepath.Join(dir, PluginName)
	_ = os.RemoveAll(root)
	if err := os.MkdirAll(filepath.Join(root, ".claude-plugin"), 0o755); err != nil {
		return "", nil, err
	}
	manifest := `{"name":"` + PluginName + `","version":"1.0.0","description":"Skills del catálogo elegidas por Mission Control para esta tarea"}`
	if err := os.WriteFile(filepath.Join(root, ".claude-plugin", "plugin.json"), []byte(manifest), 0o644); err != nil {
		return "", nil, err
	}
	for _, s := range cat {
		dst := filepath.Join(root, "skills", s.Name)
		if _, err := os.Stat(dst); err == nil {
			continue // mismo nombre desde otro plugin: basta con una
		}
		if err := copyDir(s.Dir, dst, maxSkillBytes); err != nil {
			return "", nil, err
		}
		ids[s.ID] = PluginName + ":" + s.Name
	}
	return root, ids, nil
}

var errTooBig = errors.New("la skill es demasiado grande para copiarla")

// copyDir copia una carpeta sin seguir enlaces y con un tope de tamaño total.
func copyDir(src, dst string, budget int64) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			if p != src && hidden(d.Name()) {
				return filepath.SkipDir
			}
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if budget -= info.Size(); budget < 0 {
			return errTooBig
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	})
}

var accents = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")

// Home es la carpeta de configuración de Claude Code de la persona
// (CLAUDE_CONFIG_DIR o ~/.claude).
func Home() string {
	if d := os.Getenv("CLAUDE_CONFIG_DIR"); d != "" {
		return d
	}
	h, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(h, ".claude")
}
