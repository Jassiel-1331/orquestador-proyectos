package claude

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	cases := []struct {
		line     string
		wantType string
		result   bool
	}{
		{`{"type":"system","subtype":"init","session_id":"s1","model":"claude-haiku"}`, "agent.started", false},
		{`{"type":"assistant","message":{"content":[{"type":"text","text":"hola"}]},"parent_tool_use_id":null}`, "agent.message", false},
		{`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"Edit","input":{"file_path":"a.go"}}]}}`, "tool.started", false},
		{`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t2","name":"Task","input":{"description":"revisar"}}]}}`, "agent.delegated", false},
		{`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t1","is_error":true,"content":"boom"}]}}`, "tool.finished", false},
		{`{"type":"rate_limit_event","rate_limit_info":{"unifiedWindows":{"five_hour":{"utilization":0.08}}}}`, "agent.limits", false},
		{`{"type":"result","subtype":"success","is_error":false,"num_turns":3,"total_cost_usd":0.02,"session_id":"s1","result":"listo"}`, "agent.finished", true},
	}
	for _, c := range cases {
		evs, res, err := Parse([]byte(c.line))
		if err != nil {
			t.Fatalf("%s: %v", c.line, err)
		}
		if len(evs) != 1 || evs[0].Type != c.wantType {
			t.Fatalf("%s: eventos = %+v, se esperaba %s", c.line, evs, c.wantType)
		}
		if (res != nil) != c.result {
			t.Fatalf("%s: result = %v", c.line, res)
		}
	}

	evs, _, _ := Parse([]byte(`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"Edit","input":{"file_path":"a.go"}}]}}`))
	if evs[0].Summary != "Edit · a.go" {
		t.Fatalf("resumen inesperado: %q", evs[0].Summary)
	}
	_, res, _ := Parse([]byte(`{"type":"result","subtype":"error_max_turns","is_error":false}`))
	if !res.IsError {
		t.Fatal("un subtype distinto de success debe contar como error")
	}
}

// Lo que un subagente devuelve al agente que lo lanzó se adjunta al terminar,
// sin el identificador ni el consumo; las demás herramientas no lo guardan.
func TestStreamSubagentResult(t *testing.T) {
	var s Stream
	lines := []string{
		`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t9","name":"Agent","input":{"description":"Mapa de rutas","subagent_type":"Explore"}}]}}`,
		`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t10","name":"Read","input":{"file_path":"a.go"}}]},"parent_tool_use_id":"t9"}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t10","content":"package a"}]},"parent_tool_use_id":"t9"}`,
		`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":"t9","content":[{"type":"text","text":"Hay 3 rutas: /, /ajustes y /tareas."},{"type":"text","text":"agentId: a1b2c3 (for resuming)\n<usage>total_tokens: 900</usage>"}]}]}}`,
	}
	var evs []Event
	for _, l := range lines {
		e, _, err := s.Parse([]byte(l))
		if err != nil {
			t.Fatal(err)
		}
		evs = append(evs, e...)
	}
	if got := evs[1].Payload["parentToolUseId"]; got != "t9" {
		t.Fatalf("la acción del subagente debe apuntar a su delegación: %v", got)
	}
	if _, ok := evs[2].Payload["result"]; ok {
		t.Fatal("una herramienta normal no debe guardar su salida")
	}
	if got := evs[3].Payload["result"]; got != "Hay 3 rutas: /, /ajustes y /tareas." {
		t.Fatalf("resultado del subagente = %q", got)
	}
	if evs[3].Summary != "Subagente terminó" {
		t.Fatalf("resumen = %q", evs[3].Summary)
	}
	if e, _, _ := Parse([]byte(lines[3])); e[0].Payload["result"] != nil {
		t.Fatal("Parse sin memoria no conoce las delegaciones")
	}
}

// RN-02: planificador y revisor no pueden editar ni ejecutar shell; el programador sí edita.
func TestArgsPermissionsByRole(t *testing.T) {
	ro := strings.Join(Args(Options{ReadOnly: true, MaxTurns: 40}), " ")
	for _, want := range []string{"--permission-mode default", "--disallowedTools", "Edit", "Write", "Bash", "PowerShell", "--max-turns 40"} {
		if !strings.Contains(ro, want) {
			t.Errorf("solo lectura: falta %q en %s", want, ro)
		}
	}
	rw := strings.Join(Args(Options{ResumeSession: "s1", Model: "haiku"}), " ")
	if !strings.Contains(rw, "--permission-mode acceptEdits") || strings.Contains(rw, "--disallowedTools") {
		t.Errorf("programador: %s", rw)
	}
	if !strings.Contains(rw, "--resume s1") || !strings.Contains(rw, "--model haiku") {
		t.Errorf("sesión y modelo: %s", rw)
	}
}

// RN-08: las skills del catálogo se cargan con --plugin-dir; con el ajuste «no», sin skills.
// El evento de inicio informa qué skills tiene el agente y el uso de una se resume con su nombre.
func TestSkillsArgsAndStream(t *testing.T) {
	a := strings.Join(Args(Options{PluginDirs: []string{`C:\tmp\mc-catalogo`}}), " ")
	if !strings.Contains(a, `--plugin-dir C:\tmp\mc-catalogo`) || strings.Contains(a, "--disable-slash-commands") {
		t.Fatalf("args = %s", a)
	}
	if a := strings.Join(Args(Options{NoSkills: true}), " "); !strings.Contains(a, "--disable-slash-commands") {
		t.Fatalf("sin skills: %s", a)
	}
	evs, _, _ := Parse([]byte(`{"type":"system","subtype":"init","session_id":"s1","model":"haiku","skills":["convenciones","mc-catalogo:frontend-design"]}`))
	if got, _ := evs[0].Payload["skills"].([]string); len(got) != 2 || got[1] != "mc-catalogo:frontend-design" {
		t.Fatalf("skills del init = %v", evs[0].Payload["skills"])
	}
	evs, _, _ = Parse([]byte(`{"type":"assistant","message":{"content":[{"type":"tool_use","id":"t1","name":"Skill","input":{"skill":"mc-catalogo:frontend-design"}}]}}`))
	if len(evs) != 1 || evs[0].Summary != "Skill · mc-catalogo:frontend-design" {
		t.Fatalf("resumen = %+v", evs)
	}
}

// RN-09: el proyecto puede permitir internet al programador (WebFetch, WebSearch) y la app
// conoce las acciones que Claude Code negó por falta de permiso, sin repetidas.
func TestAllowedToolsAndDenials(t *testing.T) {
	a := strings.Join(Args(Options{AllowedTools: WebTools}), " ")
	if !strings.Contains(a, "--allowedTools WebFetch WebSearch") {
		t.Fatalf("args = %s", a)
	}
	if a := strings.Join(Args(Options{}), " "); strings.Contains(a, "--allowedTools") {
		t.Fatalf("sin permiso de internet: %s", a)
	}
	_, res, _ := Parse([]byte(`{"type":"result","subtype":"success","num_turns":3,"result":"ok","permission_denials":[` +
		`{"tool_name":"Bash","tool_use_id":"t1","tool_input":{"command":"curl -sI https://es.wikipedia.org"}},` +
		`{"tool_name":"WebFetch","tool_use_id":"t2","tool_input":{"url":"https://es.wikipedia.org","prompt":"póster"}},` +
		`{"tool_name":"Bash","tool_use_id":"t3","tool_input":{"command":"curl -sI https://es.wikipedia.org"}}]}`))
	if res == nil || len(res.Denied) != 2 || res.Denied[0] != "Bash · curl -sI https://es.wikipedia.org" || res.Denied[1] != "WebFetch · https://es.wikipedia.org" {
		t.Fatalf("denegadas = %#v", res)
	}
}
