package skills

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func skillMD(name, desc string) string {
	return "---\nname: " + name + "\ndescription: " + desc + "\n---\n\n# " + name + "\n"
}

// Encuentra las skills del proyecto, las personales (también agrupadas) y las del
// catálogo; las instaladas tienen prioridad y no se busca dentro de una skill.
func TestDiscover(t *testing.T) {
	repo, home := t.TempDir(), t.TempDir()
	write(t, filepath.Join(repo, ".claude/skills/convenciones/SKILL.md"), skillMD("convenciones", "Reglas de estilo del equipo"))
	write(t, filepath.Join(home, "skills/pdf/SKILL.md"), skillMD("pdf", "Leer y crear PDF"))
	write(t, filepath.Join(home, "skills/pdf/adapters/otro/SKILL.md"), skillMD("otro", "no es una skill aparte"))
	write(t, filepath.Join(home, "skills/synced/abc/xlsx/SKILL.md"), "---\nname: xlsx\ndescription: >\n  Hojas de cálculo\n  y fórmulas\n---\n")
	write(t, filepath.Join(home, "skills/.trash/vieja/SKILL.md"), skillMD("vieja", "borrada"))
	mk := filepath.Join(home, "plugins/marketplaces/oficial")
	write(t, filepath.Join(mk, "plugins/frontend-design/skills/frontend-design/SKILL.md"), skillMD("frontend-design", "\"Create distinctive frontend interfaces\""))
	write(t, filepath.Join(mk, "external_plugins/docs/skills/pdf/SKILL.md"), skillMD("pdf", "duplicada: ya instalada"))

	inv := Discover(repo, home)
	var got []string
	for _, s := range inv.Installed {
		got = append(got, s.Source+":"+s.ID)
	}
	if strings.Join(got, ",") != "proyecto:convenciones,personal:pdf,personal:xlsx" {
		t.Fatalf("instaladas = %v", got)
	}
	if len(inv.Catalog) != 1 || inv.Catalog[0].ID != "frontend-design:frontend-design" || inv.Catalog[0].Description != "Create distinctive frontend interfaces" {
		t.Fatalf("catálogo = %+v", inv.Catalog)
	}
	if d := inv.Installed[2].Description; d != "Hojas de cálculo y fórmulas" {
		t.Fatalf("descripción en varias líneas = %q", d)
	}
}

// Una tarea en español encuentra la skill descrita en inglés.
func TestRank(t *testing.T) {
	list := []Skill{
		{Name: "pdf", Description: "Read and create PDF files"},
		{Name: "frontend-design", Description: "Create distinctive frontend interfaces with high design quality"},
		{Name: "xlsx", Description: "Spreadsheets"},
	}
	got := Rank(list, "Rediseñar la interfaz de la página de inicio según el diseño de la persona", 2)
	if len(got) != 2 || got[0].Name != "frontend-design" {
		t.Fatalf("orden = %+v", got)
	}
}

// Prepare copia solo la skill elegida a un plugin temporal, sin carpetas ocultas.
func TestPrepare(t *testing.T) {
	src := t.TempDir()
	write(t, filepath.Join(src, "SKILL.md"), skillMD("frontend-design", "diseño"))
	write(t, filepath.Join(src, "referencia/tipos.md"), "tipografías")
	write(t, filepath.Join(src, ".git/config"), "x")
	dir := t.TempDir()
	root, ids, err := Prepare(dir, []Skill{
		{ID: "frontend-design:frontend-design", Name: "frontend-design", Source: SourceCatalog, Dir: src},
		{ID: "pdf", Name: "pdf", Source: SourcePersonal},
	})
	if err != nil {
		t.Fatal(err)
	}
	if ids["frontend-design:frontend-design"] != "mc-catalogo:frontend-design" || len(ids) != 1 {
		t.Fatalf("ids = %v", ids)
	}
	for _, p := range []string{".claude-plugin/plugin.json", "skills/frontend-design/SKILL.md", "skills/frontend-design/referencia/tipos.md"} {
		if _, err := os.Stat(filepath.Join(root, p)); err != nil {
			t.Fatalf("falta %s: %v", p, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "skills/frontend-design/.git")); err == nil {
		t.Fatal("no debe copiar carpetas ocultas")
	}
	if r, ids, _ := Prepare(t.TempDir(), nil); r != "" || len(ids) != 0 {
		t.Fatal("sin skills del catálogo no se crea plugin")
	}
}
