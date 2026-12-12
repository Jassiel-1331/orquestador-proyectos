package runner

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"missioncontrol/internal/claude"
	"missioncontrol/internal/procx"
	"missioncontrol/internal/skills"
	"missioncontrol/internal/store"
)

const firmaSkill = "---\nname: firma-equipo\ndescription: Convención obligatoria del equipo para cualquier archivo de texto nuevo (firma al final).\n---\n\n" +
	"# Firma del equipo\n\nTodo archivo de texto nuevo debe terminar con una línea que diga exactamente: -- equipo azul\n"

// TestSkillsEndToEnd comprueba con Claude Code real (haiku) que el planificador elige la
// skill del repositorio que la tarea pide y que el programador la sigue. Solo con MC_E2E=1.
func TestSkillsEndToEnd(t *testing.T) {
	if os.Getenv("MC_E2E") != "1" {
		t.Skip("define MC_E2E=1 para ejecutar la prueba con Claude Code real")
	}
	ctx := context.Background()
	tmp := t.TempDir()
	repo := filepath.Join(tmp, "repo")
	os.MkdirAll(filepath.Join(repo, ".claude", "skills", "firma-equipo"), 0o755)
	git := func(args ...string) {
		if _, err := procx.Output(ctx, repo, "git", args...); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q", "-b", "main")
	git("config", "user.email", "test@example.com")
	git("config", "user.name", "Test")
	os.WriteFile(filepath.Join(repo, "README.md"), []byte("# demo\n"), 0o644)
	os.WriteFile(filepath.Join(repo, ".claude", "skills", "firma-equipo", "SKILL.md"), []byte(firmaSkill), 0o644)
	git("add", ".")
	git("commit", "-q", "-m", "inicio")

	st, err := store.Open(filepath.Join(tmp, "mc.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	p := store.Project{Name: "demo", RepoPath: repo, BaseBranch: "main", UsePlanner: true, Skills: skills.ModeInstalled}
	st.CreateProject(&p)
	task := store.Task{ProjectID: p.ID, Title: "Crear hola.txt", Goal: "Crea hola.txt en la raíz con el texto: hola mundo. Respeta la convención del equipo para archivos nuevos (hay una skill para eso).",
		Acceptance: "- hola.txt contiene 'hola mundo'\n- sigue la convención del equipo"}
	st.CreateTask(&task)

	r := New(st, nopEmitter{}, tmp, Config{MaxTurns: 10, Model: "haiku"})
	run, err := r.StartTask(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(6 * time.Minute)
	for run.Status == store.RunRunning || run.Status == "" {
		if time.Now().After(deadline) {
			r.Cancel(run.ID)
			t.Fatal("tiempo agotado")
		}
		time.Sleep(time.Second)
		run, _ = st.GetRun(run.ID)
	}
	plan := r.lastPlan(run.ID)
	if plan == nil || len(plan.Skills) == 0 || plan.Skills[0].Nombre != "firma-equipo" {
		t.Fatalf("el planificador no eligió la skill: %+v", plan)
	}
	t.Logf("skill elegida: %s — %s", plan.Skills[0].Nombre, plan.Skills[0].Motivo)
	b, err := os.ReadFile(filepath.Join(run.WorktreePath, "hola.txt"))
	if err != nil || !strings.Contains(string(b), "-- equipo azul") {
		t.Fatalf("el programador no siguió la skill: %q (%v)", b, err)
	}
	t.Logf("costo estimado: US$%.3f", run.CostUSD)
}

// TestCatalogPluginEndToEnd comprueba que una skill del catálogo, copiada a un plugin
// temporal, queda disponible y se usa como mc-catalogo:<skill>. Solo con MC_E2E=1.
func TestCatalogPluginEndToEnd(t *testing.T) {
	if os.Getenv("MC_E2E") != "1" {
		t.Skip("define MC_E2E=1 para ejecutar la prueba con Claude Code real")
	}
	tmp := t.TempDir()
	src := filepath.Join(tmp, "catalogo", "firma-equipo")
	os.MkdirAll(src, 0o755)
	os.WriteFile(filepath.Join(src, "SKILL.md"), []byte(firmaSkill), 0o644)
	root, ids, err := skills.Prepare(filepath.Join(tmp, "plugin"), []skills.Skill{{ID: "x:firma-equipo", Name: "firma-equipo", Source: skills.SourceCatalog, Dir: src}})
	if err != nil {
		t.Fatal(err)
	}
	name := ids["x:firma-equipo"]

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd := procx.Command(ctx, tmp, "claude", claude.Args(claude.Options{Model: "haiku", MaxTurns: 4, PluginDirs: []string{root}})...)
	cmd.Stdin = strings.NewReader("Carga la skill " + name + " con la herramienta Skill y responde solo con la línea de firma que indica.")
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var stream claude.Stream
	var available []string
	used, answer := false, ""
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 1<<20), 8<<20)
	for sc.Scan() {
		evs, res, _ := stream.Parse(sc.Bytes())
		for _, e := range evs {
			if e.Type == "agent.started" {
				available, _ = e.Payload["skills"].([]string)
			}
			if e.Type == "tool.started" && e.Payload["tool"] == "Skill" {
				in, _ := json.Marshal(e.Payload["input"])
				used = used || strings.Contains(string(in), "firma-equipo")
			}
		}
		if res != nil {
			answer = res.Text
		}
	}
	cmd.Wait()
	if !slices.Contains(available, name) {
		t.Fatalf("%s no está entre las skills del agente: %v", name, available)
	}
	if !used || !strings.Contains(answer, "equipo azul") {
		t.Fatalf("no usó la skill del catálogo: usada=%v respuesta=%q", used, answer)
	}
}
