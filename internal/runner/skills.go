package runner

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"missioncontrol/internal/skills"
	"missioncontrol/internal/store"
)

// PlanSkill es una skill que el planificador eligió para la tarea.
type PlanSkill struct {
	Nombre string `json:"nombre"`           // como la pide el agente (catálogo: plugin:skill)
	Motivo string `json:"motivo"`           // para qué sirve en esta tarea
	Fuente string `json:"fuente,omitempty"` // instalada | catalogo (lo completa Mission Control)
}

// maxCatalogInPrompt limita cuántas skills del catálogo se ofrecen al planificador.
const maxCatalogInPrompt = 40

// teamSkills es lo que el equipo puede usar y lo que eligió en una ejecución.
type teamSkills struct {
	off     bool
	catalog []skills.Skill    // del catálogo, ofrecidas al planificador
	chosen  []PlanSkill       // elegidas por el planificador (ya validadas)
	invoke  map[string]string // nombre del catálogo → nombre en la ejecución (mc-catalogo:…)
	plugins []string          // carpetas para --plugin-dir
	dir     string            // carpeta temporal del plugin
}

// skillsFor busca las skills según el ajuste del proyecto y ordena las del
// catálogo por relevancia para la tarea.
func skillsFor(proj store.Project, task store.Task) *teamSkills {
	ts := &teamSkills{invoke: map[string]string{}}
	switch proj.Skills {
	case skills.ModeOff:
		ts.off = true
		return ts
	case skills.ModeInstalled:
		return ts
	}
	inv := skills.Discover(proj.RepoPath, skills.Home())
	text := task.Title + " " + task.Goal + " " + task.Acceptance + " " + filepath.Base(task.Reference)
	ts.catalog = skills.Rank(inv.Catalog, text, maxCatalogInPrompt)
	return ts
}

// resolve se queda con las skills elegidas que existen de verdad: las que el agente
// tenía disponibles (lista del CLI al iniciar) o las del catálogo ofrecidas. Descarta
// nombres inventados y repetidos; como mucho 3.
func (ts *teamSkills) resolve(picked []PlanSkill, available []string) []PlanSkill {
	avail := map[string]string{} // nombre o sufijo → nombre completo
	for _, n := range available {
		avail[strings.ToLower(n)] = n
		if _, base, ok := strings.Cut(n, ":"); ok {
			if _, dup := avail[strings.ToLower(base)]; !dup {
				avail[strings.ToLower(base)] = n
			}
		}
	}
	cat := map[string]string{}
	for _, s := range ts.catalog {
		cat[strings.ToLower(s.ID)] = s.ID
		if _, dup := cat[strings.ToLower(s.Name)]; !dup {
			cat[strings.ToLower(s.Name)] = s.ID
		}
	}
	var out []PlanSkill
	seen := map[string]bool{}
	for _, p := range picked {
		key := strings.ToLower(strings.TrimSpace(p.Nombre))
		switch {
		case avail[key] != "":
			p.Nombre, p.Fuente = avail[key], "instalada"
		case cat[key] != "":
			p.Nombre, p.Fuente = cat[key], "catalogo"
		default:
			continue
		}
		if seen[p.Nombre] || len(out) == 3 {
			continue
		}
		seen[p.Nombre] = true
		out = append(out, p)
	}
	return out
}

// prepare carga las skills del catálogo elegidas en un plugin temporal para esta
// ejecución. Las que no se pudieron preparar se quitan de la lista.
func (ts *teamSkills) prepare(dir string) error {
	var cat []skills.Skill
	for _, c := range ts.chosen {
		if c.Fuente != "catalogo" {
			continue
		}
		for _, s := range ts.catalog {
			if s.ID == c.Nombre {
				cat = append(cat, s)
			}
		}
	}
	if len(cat) == 0 {
		return nil
	}
	root, ids, err := skills.Prepare(dir, cat)
	if err != nil {
		ts.dropCatalog()
		return err
	}
	ts.dir, ts.invoke = dir, ids
	ts.plugins = []string{root}
	return nil
}

func (ts *teamSkills) dropCatalog() {
	var keep []PlanSkill
	for _, c := range ts.chosen {
		if c.Fuente != "catalogo" {
			keep = append(keep, c)
		}
	}
	ts.chosen = keep
}

func (ts *teamSkills) cleanup() {
	if ts.dir != "" {
		_ = os.RemoveAll(ts.dir)
	}
}

// names devuelve cómo se invocan las skills elegidas, para mostrarlas.
func (ts *teamSkills) names() []string {
	out := make([]string, 0, len(ts.chosen))
	for _, c := range ts.chosen {
		if v, ok := ts.invoke[c.Nombre]; ok {
			out = append(out, v)
		} else {
			out = append(out, c.Nombre)
		}
	}
	return out
}

// lastPlan recupera el plan de un intento (para reanudarlo tras una devolución).
func (r *Runner) lastPlan(runID string) *Plan {
	steps, _ := r.st.ListSteps(runID)
	for i := len(steps) - 1; i >= 0; i-- {
		if steps[i].Role != store.RolePlan {
			continue
		}
		var d Detail
		if json.Unmarshal(steps[i].Detail, &d) == nil && d.Plan != nil {
			return d.Plan
		}
	}
	return nil
}
