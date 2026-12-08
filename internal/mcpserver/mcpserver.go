// Package mcpserver expone Mission Control como servidor MCP (Model Context Protocol),
// para que Claude Code, Claude Desktop u otro cliente MCP pueda consultar proyectos y
// delegarle tareas al equipo de agentes.
//
// El servidor vive dentro de la app de escritorio y escucha solo en 127.0.0.1 con el
// transporte «Streamable HTTP» (POST /mcp, respuestas JSON). Así lo que un cliente pide
// se ve en vivo en el lienzo de la app. Para clientes que solo hablan stdio está Bridge,
// que reenvía cada mensaje de stdin al servidor HTTP.
//
// Regla de negocio: por MCP se puede crear, iniciar y consultar trabajo, pero no
// aprobar ni fusionar. Esa decisión es siempre de una persona en la app.
package mcpserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"missioncontrol/internal/store"
)

// Backend es lo que el servidor necesita de Mission Control (lo cumple MissionService).
type Backend interface {
	ListProjects() ([]store.ProjectSummary, error)
	ListTasks(projectID string) ([]store.Task, error)
	CreateTask(projectID, title, goal, acceptance, reference string) (store.Task, error)
	StartTask(taskID string) (store.Run, error)
	ListRuns(taskID string) ([]store.Run, error)
	ListSteps(runID string) ([]store.Step, error)
}

// Versiones del protocolo que el servidor entiende (la primera es la preferida).
var protocolVersions = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

const serverName = "mission-control"

// Version se informa a los clientes en initialize.
var Version = "1.0.0"

// Server atiende mensajes JSON-RPC de MCP.
type Server struct {
	b Backend
}

func New(b Backend) *Server { return &Server{b: b} }

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Códigos de error de JSON-RPC 2.0.
const (
	errParse          = -32700
	errInvalidRequest = -32600
	errMethodNotFound = -32601
	errInvalidParams  = -32602
)

// Handle procesa un mensaje (o un lote) y devuelve la respuesta serializada.
// Devuelve nil si el mensaje solo contenía notificaciones (no llevan respuesta).
func (s *Server) Handle(msg []byte) []byte {
	trim := strings.TrimSpace(string(msg))
	if strings.HasPrefix(trim, "[") {
		var batch []json.RawMessage
		if err := json.Unmarshal(msg, &batch); err != nil {
			return marshal(response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{errParse, "JSON inválido"}})
		}
		out := []json.RawMessage{}
		for _, m := range batch {
			if r := s.Handle(m); r != nil {
				out = append(out, r)
			}
		}
		if len(out) == 0 {
			return nil
		}
		return marshal(out)
	}
	var req request
	if err := json.Unmarshal(msg, &req); err != nil {
		return marshal(response{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcError{errParse, "JSON inválido"}})
	}
	if req.JSONRPC != "2.0" || req.Method == "" {
		return marshal(response{JSONRPC: "2.0", ID: idOrNull(req.ID), Error: &rpcError{errInvalidRequest, "petición JSON-RPC inválida"}})
	}
	if len(req.ID) == 0 { // notificación: notifications/initialized, cancelled…
		return nil
	}
	result, rerr := s.dispatch(req)
	resp := response{JSONRPC: "2.0", ID: req.ID}
	if rerr != nil {
		resp.Error = rerr
	} else {
		resp.Result = result
	}
	return marshal(resp)
}

func (s *Server) dispatch(req request) (any, *rpcError) {
	switch req.Method {
	case "initialize":
		var p struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		json.Unmarshal(req.Params, &p)
		version := protocolVersions[0]
		for _, v := range protocolVersions {
			if v == p.ProtocolVersion {
				version = v
			}
		}
		return map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": serverName, "title": "Mission Control", "version": Version},
			"instructions": "Mission Control orquesta un equipo de agentes (planificador, programador, pruebas, revisor) " +
				"sobre worktrees de git. Usa list_projects para ver los proyectos, create_task para delegar trabajo y " +
				"task_status para seguirlo. La aprobación y la fusión las hace siempre una persona en la app.",
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		return map[string]any{"tools": tools}, nil
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil || p.Name == "" {
			return nil, &rpcError{errInvalidParams, "falta el nombre de la herramienta"}
		}
		if !knownTool(p.Name) {
			return nil, &rpcError{errInvalidParams, "herramienta desconocida: " + p.Name}
		}
		out, err := s.call(p.Name, p.Arguments)
		if err != nil {
			// Los fallos de la herramienta se informan al modelo como resultado con isError.
			return toolResult(map[string]any{"error": err.Error()}, true), nil
		}
		return toolResult(out, false), nil
	}
	return nil, &rpcError{errMethodNotFound, "método no soportado: " + req.Method}
}

func toolResult(v any, isError bool) map[string]any {
	text, _ := json.MarshalIndent(v, "", "  ")
	r := map[string]any{
		"content": []map[string]any{{"type": "text", "text": string(text)}},
		"isError": isError,
	}
	if m, ok := v.(map[string]any); ok && !isError {
		r["structuredContent"] = m
	}
	return r
}

// ---- Herramientas ----

type tool struct {
	Name        string         `json:"name"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations map[string]any `json:"annotations,omitempty"`
}

func obj(required []string, props map[string]any) map[string]any {
	s := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func str(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }

var readOnly = map[string]any{"readOnlyHint": true, "openWorldHint": false}

var tools = []tool{
	{
		Name: "list_projects", Title: "Listar proyectos",
		Description: "Lista los proyectos registrados en Mission Control con su repositorio, rama base y cuántas tareas tiene en cada estado.",
		InputSchema: obj(nil, map[string]any{}), Annotations: readOnly,
	},
	{
		Name: "list_tasks", Title: "Listar tareas",
		Description: "Lista las tareas de un proyecto con su estado (pendiente, ejecutando, revision, fallida, completada).",
		InputSchema: obj([]string{"project_id"}, map[string]any{"project_id": str("Id del proyecto (de list_projects).")}),
		Annotations: readOnly,
	},
	{
		Name: "create_task", Title: "Crear tarea",
		Description: "Crea una tarea en un proyecto. Con start=true el equipo de agentes empieza a trabajar en ella " +
			"en un worktree aislado; el resultado queda esperando la revisión de una persona en la app.",
		InputSchema: obj([]string{"project_id", "title", "goal"}, map[string]any{
			"project_id": str("Id del proyecto (de list_projects)."),
			"title":      str("Título corto de la tarea."),
			"goal":       str("Qué hay que conseguir, con el contexto necesario."),
			"acceptance": str("Criterios de aceptación, uno por línea (opcional)."),
			"start":      map[string]any{"type": "boolean", "description": "Si es true, el equipo empieza en cuanto se crea."},
		}),
		Annotations: map[string]any{"readOnlyHint": false, "destructiveHint": false, "openWorldHint": false},
	},
	{
		Name: "start_task", Title: "Iniciar tarea",
		Description: "Pone al equipo de agentes a trabajar en una tarea pendiente, fallida o devuelta (crea un intento nuevo).",
		InputSchema: obj([]string{"task_id"}, map[string]any{"task_id": str("Id de la tarea.")}),
		Annotations: map[string]any{"readOnlyHint": false, "destructiveHint": false, "openWorldHint": false},
	},
	{
		Name: "task_status", Title: "Estado de una tarea",
		Description: "Devuelve el estado de una tarea y de su último intento: en qué rol va el equipo, qué ha hecho cada " +
			"paso y si espera la decisión de una persona.",
		InputSchema: obj([]string{"task_id"}, map[string]any{"task_id": str("Id de la tarea.")}),
		Annotations: readOnly,
	},
}

func knownTool(name string) bool {
	for _, t := range tools {
		if t.Name == name {
			return true
		}
	}
	return false
}

type args struct {
	ProjectID  string `json:"project_id"`
	TaskID     string `json:"task_id"`
	Title      string `json:"title"`
	Goal       string `json:"goal"`
	Acceptance string `json:"acceptance"`
	Start      bool   `json:"start"`
}

func (s *Server) call(name string, raw json.RawMessage) (map[string]any, error) {
	var a args
	if len(raw) > 0 && string(raw) != "null" {
		if err := json.Unmarshal(raw, &a); err != nil {
			return nil, fmt.Errorf("argumentos inválidos: %v", err)
		}
	}
	need := func(v, field string) error {
		if strings.TrimSpace(v) == "" {
			return fmt.Errorf("falta %s", field)
		}
		return nil
	}
	switch name {
	case "list_projects":
		ps, err := s.b.ListProjects()
		if err != nil {
			return nil, err
		}
		out := []map[string]any{}
		for _, p := range ps {
			out = append(out, map[string]any{
				"id": p.ID, "name": p.Name, "repoPath": p.RepoPath, "baseBranch": p.BaseBranch, "taskCounts": p.Counts,
			})
		}
		return map[string]any{"projects": out}, nil

	case "list_tasks":
		if err := need(a.ProjectID, "project_id"); err != nil {
			return nil, err
		}
		ts, err := s.b.ListTasks(a.ProjectID)
		if err != nil {
			return nil, err
		}
		out := []map[string]any{}
		for _, t := range ts {
			out = append(out, taskView(t))
		}
		return map[string]any{"tasks": out}, nil

	case "create_task":
		for _, f := range []struct{ v, n string }{{a.ProjectID, "project_id"}, {a.Title, "title"}, {a.Goal, "goal"}} {
			if err := need(f.v, f.n); err != nil {
				return nil, err
			}
		}
		t, err := s.b.CreateTask(a.ProjectID, strings.TrimSpace(a.Title), strings.TrimSpace(a.Goal), strings.TrimSpace(a.Acceptance), "")
		if err != nil {
			return nil, err
		}
		out := map[string]any{"task": taskView(t)}
		if a.Start {
			run, err := s.b.StartTask(t.ID)
			if err != nil {
				out["startError"] = err.Error()
			} else {
				out["run"] = runView(run)
				t.Status = store.TaskRunning
				out["task"] = taskView(t)
			}
		}
		return out, nil

	case "start_task":
		if err := need(a.TaskID, "task_id"); err != nil {
			return nil, err
		}
		run, err := s.b.StartTask(a.TaskID)
		if err != nil {
			return nil, err
		}
		return map[string]any{"run": runView(run), "next": "Consulta el avance con task_status."}, nil

	case "task_status":
		if err := need(a.TaskID, "task_id"); err != nil {
			return nil, err
		}
		return s.status(a.TaskID)
	}
	return nil, errors.New("herramienta desconocida")
}

func (s *Server) status(taskID string) (map[string]any, error) {
	runs, err := s.b.ListRuns(taskID)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"taskId": taskID, "attempts": len(runs)}
	if len(runs) == 0 {
		out["state"] = "sin iniciar"
		out["next"] = "Usa start_task para que el equipo empiece."
		return out, nil
	}
	sort.SliceStable(runs, func(i, j int) bool { return runs[i].Attempt > runs[j].Attempt })
	run := runs[0]
	out["run"] = runView(run)
	steps, _ := s.b.ListSteps(run.ID)
	sv := []map[string]any{}
	for _, st := range steps {
		sv = append(sv, map[string]any{
			"role": roleName(st.Role), "iteration": st.Iteration, "status": st.Status, "summary": st.Summary,
		})
	}
	out["steps"] = sv
	switch run.Status {
	case store.RunRunning:
		out["state"] = "el equipo está trabajando (" + roleName(run.Stage) + ")"
		out["next"] = "Vuelve a consultar en un rato."
	case store.RunReview:
		out["state"] = "esperando la decisión de una persona"
		out["needsHuman"] = true
		out["next"] = "Una persona debe revisar, probar y aprobar o devolver la entrega en la app de Mission Control."
	case store.RunApproved:
		out["state"] = "aprobada y fusionada"
	default:
		out["state"] = run.Status
	}
	return out, nil
}

func taskView(t store.Task) map[string]any {
	return map[string]any{"id": t.ID, "projectId": t.ProjectID, "title": t.Title, "status": t.Status, "goal": t.Goal}
}

func runView(r store.Run) map[string]any {
	v := map[string]any{
		"id": r.ID, "attempt": r.Attempt, "status": r.Status, "stage": roleName(r.Stage),
		"branch": r.Branch, "costUsd": r.CostUSD,
	}
	if r.Error != "" {
		v["error"] = r.Error
	}
	if r.DiffStat != "" {
		v["diffStat"] = r.DiffStat
	}
	if r.MergeCommit != "" {
		v["mergeCommit"] = r.MergeCommit
	}
	return v
}

func roleName(role string) string {
	switch role {
	case store.RolePlan:
		return "planificador"
	case store.RoleImplement:
		return "programador"
	case store.RoleTest:
		return "pruebas"
	case store.RoleReview:
		return "revisor"
	case store.RoleHuman:
		return "persona"
	}
	return role
}

func idOrNull(id json.RawMessage) json.RawMessage {
	if len(id) == 0 {
		return json.RawMessage("null")
	}
	return id
}

func marshal(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
