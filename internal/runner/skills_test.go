package runner

import (
	"strings"
	"testing"

	"missioncontrol/internal/skills"
	"missioncontrol/internal/store"
)

// RN-08: solo se usan skills que existen; las del catálogo se cargan con su nombre
// temporal y la persona puede desactivarlas por proyecto.
func TestResolveSkills(t *testing.T) {
	ts := &teamSkills{invoke: map[string]string{}, catalog: []skills.Skill{
		{ID: "frontend-design:frontend-design", Name: "frontend-design", Source: skills.SourceCatalog},
	}}
	available := []string{"convenciones", "anthropic-skills:pdf", "dataviz"}
	got := ts.resolve([]PlanSkill{
		{Nombre: "pdf", Motivo: "exportar el informe"},          // instalada, por su nombre corto
		{Nombre: "frontend-design", Motivo: "seguir el diseño"}, // del catálogo
		{Nombre: "inventada", Motivo: "no existe"},              // se descarta
		{Nombre: "anthropic-skills:pdf", Motivo: "repetida"},    // ya elegida
		{Nombre: "dataviz", Motivo: "gráfico"},
		{Nombre: "convenciones", Motivo: "cuarta: sobra"},
	}, available)
	var names []string
	for _, s := range got {
		names = append(names, s.Fuente+":"+s.Nombre)
	}
	want := "instalada:anthropic-skills:pdf,catalogo:frontend-design:frontend-design,instalada:dataviz"
	if strings.Join(names, ",") != want {
		t.Fatalf("elegidas = %v", names)
	}
}

func TestSkillsFor(t *testing.T) {
	if ts := skillsFor(store.Project{Skills: skills.ModeOff}, store.Task{}); !ts.off {
		t.Fatal("con el ajuste «no» el equipo no usa skills")
	}
	if ts := skillsFor(store.Project{Skills: skills.ModeInstalled}, store.Task{}); ts.off || len(ts.catalog) != 0 {
		t.Fatal("con «instaladas» no se ofrece el catálogo")
	}
}

func TestSkillPrompts(t *testing.T) {
	cat := []skills.Skill{{ID: "frontend-design:frontend-design", Description: "Create distinctive frontend interfaces"}}
	p := planPrompt(store.Task{Title: "Pantalla de inicio"}, true, cat)
	if !strings.Contains(p, "## Skills") || !strings.Contains(p, "- frontend-design:frontend-design — Create distinctive") {
		t.Fatalf("el planificador debe ver el catálogo:\n%s", p)
	}
	if strings.Contains(planPrompt(store.Task{Title: "x"}, false, cat), "## Skills") {
		t.Fatal("sin skills no se mencionan")
	}
	work := skillsWorkBlock([]PlanSkill{{Nombre: "frontend-design:frontend-design", Motivo: "seguir el diseño"}},
		map[string]string{"frontend-design:frontend-design": "mc-catalogo:frontend-design"})
	if !strings.Contains(work, "- mc-catalogo:frontend-design — seguir el diseño") {
		t.Fatalf("el programador debe pedirla por su nombre temporal:\n%s", work)
	}
	impl := implementPrompt(store.Task{Title: "x"}, nil, work)
	if !strings.HasSuffix(impl, work) {
		t.Fatal("las skills van al final del encargo del programador")
	}
}
