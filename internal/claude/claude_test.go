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
