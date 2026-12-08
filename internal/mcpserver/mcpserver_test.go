package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"missioncontrol/internal/store"
)

// fake es un Backend en memoria.
type fake struct {
	tasks   []store.Task
	runs    map[string][]store.Run
	steps   map[string][]store.Step
	started []string
}

func newFake() *fake {
	return &fake{runs: map[string][]store.Run{}, steps: map[string][]store.Step{}}
}

func (f *fake) ListProjects() ([]store.ProjectSummary, error) {
	return []store.ProjectSummary{{Project: store.Project{ID: "p1", Name: "Cine", RepoPath: `C:\cine`, BaseBranch: "main"},
		Counts: map[string]int{"pendiente": 1}}}, nil
}
func (f *fake) ListTasks(pid string) ([]store.Task, error) {
	if pid != "p1" {
		return nil, errors.New("proyecto no encontrado")
	}
	return f.tasks, nil
}
func (f *fake) CreateTask(pid, title, goal, acc, ref string) (store.Task, error) {
	t := store.Task{ID: "t" + string(rune('1'+len(f.tasks))), ProjectID: pid, Title: title, Goal: goal, Acceptance: acc, Status: store.TaskPending}
	f.tasks = append(f.tasks, t)
	return t, nil
}
func (f *fake) StartTask(id string) (store.Run, error) {
	f.started = append(f.started, id)
	r := store.Run{ID: "r-" + id, TaskID: id, Attempt: len(f.runs[id]) + 1, Status: store.RunRunning, Stage: store.RolePlan}
	f.runs[id] = append(f.runs[id], r)
	return r, nil
}
func (f *fake) ListRuns(id string) ([]store.Run, error)   { return f.runs[id], nil }
func (f *fake) ListSteps(id string) ([]store.Step, error) { return f.steps[id], nil }

func call(t *testing.T, s *Server, method string, params any) map[string]any {
	t.Helper()
	p, _ := json.Marshal(params)
	out := s.Handle([]byte(`{"jsonrpc":"2.0","id":7,"method":"` + method + `","params":` + string(p) + `}`))
	var resp map[string]any
	if err := json.Unmarshal(out, &resp); err != nil {
		t.Fatalf("respuesta no es JSON: %s", out)
	}
	if resp["id"].(float64) != 7 {
		t.Fatalf("id: %v", resp["id"])
	}
	return resp
}

// callTool llama a una herramienta y devuelve su resultado decodificado e isError.
func callTool(t *testing.T, s *Server, name string, args map[string]any) (map[string]any, bool) {
	t.Helper()
	resp := call(t, s, "tools/call", map[string]any{"name": name, "arguments": args})
	if resp["error"] != nil {
		t.Fatalf("%s: error JSON-RPC %v", name, resp["error"])
	}
	res := resp["result"].(map[string]any)
	text := res["content"].([]any)[0].(map[string]any)["text"].(string)
	var v map[string]any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("%s: el texto no es JSON: %s", name, text)
	}
	return v, res["isError"].(bool)
}

func TestInitializeAndList(t *testing.T) {
	s := New(newFake())
	res := call(t, s, "initialize", map[string]any{"protocolVersion": "2025-03-26", "capabilities": map[string]any{},
		"clientInfo": map[string]any{"name": "test", "version": "1"}})["result"].(map[string]any)
	if res["protocolVersion"] != "2025-03-26" {
		t.Fatalf("debe aceptar la versión del cliente: %v", res["protocolVersion"])
	}
	if res["capabilities"].(map[string]any)["tools"] == nil {
		t.Fatal("falta la capacidad tools")
	}
	if v := call(t, s, "initialize", map[string]any{"protocolVersion": "1999-01-01"})["result"].(map[string]any)["protocolVersion"]; v != protocolVersions[0] {
		t.Fatalf("versión desconocida → la preferida: %v", v)
	}
	if out := s.Handle([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)); out != nil {
		t.Fatalf("las notificaciones no llevan respuesta: %s", out)
	}
	list := call(t, s, "tools/list", map[string]any{})["result"].(map[string]any)["tools"].([]any)
	names := []string{}
	for _, x := range list {
		tl := x.(map[string]any)
		names = append(names, tl["name"].(string))
		if tl["inputSchema"].(map[string]any)["type"] != "object" {
			t.Fatalf("%v: inputSchema debe ser un objeto", tl["name"])
		}
	}
	if got := strings.Join(names, ","); got != "list_projects,list_tasks,create_task,start_task,task_status" {
		t.Fatalf("herramientas: %s", got)
	}
	for _, n := range names {
		if n == "approve" || strings.Contains(n, "merge") {
			t.Fatal("aprobar o fusionar no se expone por MCP")
		}
	}
}

func TestToolsFlow(t *testing.T) {
	f := newFake()
	s := New(f)

	ps, _ := callTool(t, s, "list_projects", nil)
	if p := ps["projects"].([]any)[0].(map[string]any); p["id"] != "p1" || p["baseBranch"] != "main" {
		t.Fatalf("proyecto: %v", p)
	}

	if v, isErr := callTool(t, s, "create_task", map[string]any{"project_id": "p1", "title": "  "}); !isErr || !strings.Contains(v["error"].(string), "title") {
		t.Fatalf("debe exigir title: %v", v)
	}

	created, isErr := callTool(t, s, "create_task", map[string]any{"project_id": "p1", "title": "Buscador", "goal": "Añadir buscador", "start": true})
	if isErr {
		t.Fatalf("create_task: %v", created)
	}
	task := created["task"].(map[string]any)
	if task["status"] != store.TaskRunning || created["run"] == nil || len(f.started) != 1 {
		t.Fatalf("con start=true debe arrancar: %v", created)
	}

	st, _ := callTool(t, s, "task_status", map[string]any{"task_id": task["id"]})
	if !strings.Contains(st["state"].(string), "planificador") {
		t.Fatalf("estado en curso: %v", st)
	}

	// Un segundo intento que termina en revisión: task_status informa el último.
	id := task["id"].(string)
	f.runs[id] = append(f.runs[id], store.Run{ID: "r2", TaskID: id, Attempt: 2, Status: store.RunReview, Stage: store.RoleHuman})
	f.steps["r2"] = []store.Step{{Role: store.RoleImplement, Status: store.StepOK, Summary: "Hecho"}, {Role: store.RoleHuman, Status: store.StepWaiting}}
	st, _ = callTool(t, s, "task_status", map[string]any{"task_id": id})
	if st["needsHuman"] != true || st["run"].(map[string]any)["id"] != "r2" || len(st["steps"].([]any)) != 2 {
		t.Fatalf("en revisión: %v", st)
	}
	if st["steps"].([]any)[0].(map[string]any)["role"] != "programador" {
		t.Fatalf("roles con nombre legible: %v", st["steps"])
	}

	ts, _ := callTool(t, s, "list_tasks", map[string]any{"project_id": "p1"})
	if len(ts["tasks"].([]any)) != 1 {
		t.Fatalf("tareas: %v", ts)
	}
	if v, isErr := callTool(t, s, "list_tasks", map[string]any{"project_id": "nope"}); !isErr || v["error"] == nil {
		t.Fatalf("los errores del backend vuelven con isError: %v", v)
	}
	if empty, _ := callTool(t, s, "task_status", map[string]any{"task_id": "sin-runs"}); empty["state"] != "sin iniciar" {
		t.Fatalf("sin intentos: %v", empty)
	}
}

func TestProtocolErrors(t *testing.T) {
	s := New(newFake())
	if e := call(t, s, "resources/list", map[string]any{})["error"].(map[string]any); e["code"].(float64) != errMethodNotFound {
		t.Fatalf("método desconocido: %v", e)
	}
	if e := call(t, s, "tools/call", map[string]any{"name": "approve_run"})["error"].(map[string]any); e["code"].(float64) != errInvalidParams {
		t.Fatalf("herramienta desconocida: %v", e)
	}
	var resp map[string]any
	json.Unmarshal(s.Handle([]byte(`{nope`)), &resp)
	if resp["error"].(map[string]any)["code"].(float64) != errParse {
		t.Fatalf("JSON inválido: %v", resp)
	}
	var batch []map[string]any
	json.Unmarshal(s.Handle([]byte(`[{"jsonrpc":"2.0","id":1,"method":"ping"},{"jsonrpc":"2.0","method":"notifications/initialized"}]`)), &batch)
	if len(batch) != 1 {
		t.Fatalf("lote: %v", batch)
	}
}

func TestHTTPAndBridge(t *testing.T) {
	s := New(newFake())
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	endpoint := ts.URL + "/mcp"

	post := func(body, origin string) *http.Response {
		req, _ := http.NewRequest(http.MethodPost, endpoint, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	if res := post(`{"jsonrpc":"2.0","id":1,"method":"ping"}`, ""); res.StatusCode != 200 || res.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("POST: %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
	if res := post(`{"jsonrpc":"2.0","method":"notifications/initialized"}`, ""); res.StatusCode != http.StatusAccepted {
		t.Fatalf("notificación: %d", res.StatusCode)
	}
	if res := post(`{"jsonrpc":"2.0","id":1,"method":"ping"}`, "https://malicioso.example"); res.StatusCode != http.StatusForbidden {
		t.Fatalf("origen ajeno: %d", res.StatusCode)
	}
	if res, _ := http.Get(endpoint); res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET: %d", res.StatusCode)
	}

	// Puente stdio → HTTP.
	in := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}` + "\n" +
		`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n" +
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}` + "\n")
	var out bytes.Buffer
	if err := Bridge(context.Background(), endpoint, in, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], `"protocolVersion":"2025-06-18"`) || !strings.Contains(lines[1], "create_task") {
		t.Fatalf("puente: %q", lines)
	}

	// Con la app cerrada, el puente responde un error que lo explica.
	out.Reset()
	Bridge(context.Background(), "http://127.0.0.1:1/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":3,"method":"ping"}`+"\n"), &out)
	if !strings.Contains(out.String(), "no está abierto") || !strings.Contains(out.String(), `"id":3`) {
		t.Fatalf("app cerrada: %s", out.String())
	}
}

func TestListenOnlyLoopback(t *testing.T) {
	s := New(newFake())
	if _, err := s.Listen("0.0.0.0:0"); err == nil {
		t.Fatal("no debe escuchar fuera de loopback")
	}
	stop, err := s.Listen("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	stop()
}
