// Package claude es el adaptador para Claude Code CLI.
//
// Lanza `claude -p` en modo headless con salida stream-json y traduce cada
// línea a eventos propios de RepoHive. La autenticación queda dentro
// del CLI oficial: aquí nunca se leen ni se guardan credenciales.
package claude

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// Options configura una ejecución del agente.
type Options struct {
	ResumeSession string // si no está vacío, continúa esa sesión (--resume)
	MaxTurns      int
	Model         string   // vacío = modelo por defecto del CLI
	ReadOnly      bool     // sin edición de archivos (planificador y revisor)
	JSONSchema    string   // si se indica, la respuesta final llega como salida estructurada
	AddDirs       []string // carpetas extra que el agente puede leer (p. ej. la del documento de referencia)
	PluginDirs    []string // plugins cargados solo para esta ejecución (skills del catálogo)
	NoSkills      bool     // sin skills ni comandos (la persona las desactivó en el proyecto)
	AllowedTools  []string // herramientas permitidas sin aprobación (p. ej. WebFetch si el proyecto da internet)
}

// WebTools son las herramientas de internet que un proyecto puede permitir al equipo
// (RN-09). Solo leen la web: no ejecutan comandos.
var WebTools = []string{"WebFetch", "WebSearch"}

// ReadOnlyTools son las herramientas que se le quitan a un agente de solo lectura.
var readOnlyDenied = []string{"Edit", "Write", "MultiEdit", "NotebookEdit", "Bash", "PowerShell"}

// Args devuelve los argumentos del CLI. El prompt se envía por stdin.
func Args(o Options) []string {
	mode := "acceptEdits"
	if o.ReadOnly {
		mode = "default"
	}
	args := []string{"-p", "--output-format", "stream-json", "--verbose", "--permission-mode", mode}
	if o.ReadOnly {
		args = append(args, "--disallowedTools", strings.Join(readOnlyDenied, " "))
	}
	if o.JSONSchema != "" {
		args = append(args, "--json-schema", o.JSONSchema)
	}
	for _, d := range o.AddDirs {
		if d != "" {
			args = append(args, "--add-dir", d)
		}
	}
	for _, d := range o.PluginDirs {
		if d != "" {
			args = append(args, "--plugin-dir", d)
		}
	}
	if o.NoSkills {
		args = append(args, "--disable-slash-commands")
	}
	if len(o.AllowedTools) > 0 {
		args = append(args, "--allowedTools", strings.Join(o.AllowedTools, " "))
	}
	if o.MaxTurns > 0 {
		args = append(args, "--max-turns", fmt.Sprint(o.MaxTurns))
	}
	if o.Model != "" {
		args = append(args, "--model", o.Model)
	}
	if o.ResumeSession != "" {
		args = append(args, "--resume", o.ResumeSession)
	}
	return args
}

// Event es un evento normalizado producido a partir de una línea del stream.
type Event struct {
	Type    string         // agent.started, agent.message, tool.started, tool.finished, agent.limits, agent.finished
	Summary string         // texto corto para la UI
	Payload map[string]any // datos estructurados
}

// Result reúne lo que interesa del mensaje final.
type Result struct {
	SessionID  string
	CostUSD    float64
	Turns      int
	IsError    bool
	Text       string
	Structured json.RawMessage // salida estructurada cuando se pidió --json-schema
	Denied     []string        // acciones que Claude Code negó por falta de permiso (p. ej. "Bash: curl …")
}

type contentBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	IsError   bool            `json:"is_error"`
	Content   json.RawMessage `json:"content"`
}

type line struct {
	Type      string   `json:"type"`
	Subtype   string   `json:"subtype"`
	SessionID string   `json:"session_id"`
	Model     string   `json:"model"`
	Skills    []string `json:"skills"` // skills que el agente puede usar (init)
	Message   *struct {
		Content []contentBlock `json:"content"`
	} `json:"message"`
	ParentToolUseID *string `json:"parent_tool_use_id"`
	// result
	IsError           bool              `json:"is_error"`
	NumTurns          int               `json:"num_turns"`
	TotalCostUSD      float64           `json:"total_cost_usd"`
	Result            string            `json:"result"`
	PermissionDenials []json.RawMessage `json:"permission_denials"`
	StructuredOutput  json.RawMessage   `json:"structured_output"`
	// rate_limit_event
	RateLimitInfo *struct {
		UnifiedWindows map[string]struct {
			Utilization float64 `json:"utilization"`
			ResetsAt    int64   `json:"resetsAt"`
		} `json:"unifiedWindows"`
	} `json:"rate_limit_info"`
}

// Parse traduce una línea del stream. Devuelve los eventos y, si la línea es
// el resultado final, un Result no nulo.
func Parse(raw []byte) ([]Event, *Result, error) {
	return parse(raw, nil)
}

// Stream traduce el stream de un agente línea a línea. Recuerda qué herramientas
// fueron delegaciones a subagentes para adjuntar, al terminar cada una, lo que
// el subagente le devolvió al agente que lo lanzó (payload "result").
type Stream struct{ subs map[string]bool }

// Parse funciona como el Parse del paquete, con memoria de las delegaciones.
func (s *Stream) Parse(raw []byte) ([]Event, *Result, error) {
	if s.subs == nil {
		s.subs = map[string]bool{}
	}
	return parse(raw, s.subs)
}

// subResultMax limita lo que se guarda de la respuesta de un subagente.
const subResultMax = 600

var subNoise = regexp.MustCompile(`(?s)<usage>.*?</usage>|agentId:\s*\S+(\s*\([^)]*\))?`)

// subResult limpia la respuesta de un subagente: sin identificadores ni consumo.
func subResult(raw json.RawMessage) string {
	return clip(subNoise.ReplaceAllString(resultText(raw), " "), subResultMax)
}

func parse(raw []byte, subs map[string]bool) ([]Event, *Result, error) {
	var l line
	if err := json.Unmarshal(raw, &l); err != nil {
		return nil, nil, err
	}
	parent := ""
	if l.ParentToolUseID != nil {
		parent = *l.ParentToolUseID
	}
	switch l.Type {
	case "system":
		if l.Subtype == "init" {
			sum := "Agente iniciado"
			if l.Model != "" {
				sum += " · " + l.Model
			}
			return []Event{{Type: "agent.started", Summary: sum,
				Payload: map[string]any{"sessionId": l.SessionID, "model": l.Model, "skills": l.Skills}}}, nil, nil
		}
	case "assistant":
		if l.Message == nil {
			return nil, nil, nil
		}
		var out []Event
		for _, b := range l.Message.Content {
			switch b.Type {
			case "text":
				if t := strings.TrimSpace(b.Text); t != "" {
					out = append(out, Event{Type: "agent.message", Summary: clip(t, 280),
						Payload: map[string]any{"text": t, "parentToolUseId": parent}})
				}
			case "tool_use":
				typ := "tool.started"
				if b.Name == "Task" || b.Name == "Agent" {
					typ = "agent.delegated"
					if subs != nil {
						subs[b.ID] = true
					}
				}
				out = append(out, Event{Type: typ, Summary: toolSummary(b.Name, b.Input),
					Payload: map[string]any{"tool": b.Name, "toolUseId": b.ID, "parentToolUseId": parent,
						"input": clip(string(b.Input), 2000)}})
			}
		}
		return out, nil, nil
	case "user":
		if l.Message == nil {
			return nil, nil, nil
		}
		var out []Event
		for _, b := range l.Message.Content {
			if b.Type != "tool_result" {
				continue
			}
			sum := "Herramienta completada"
			if b.IsError {
				sum = "Error en herramienta: " + clip(resultText(b.Content), 200)
			}
			p := map[string]any{"toolUseId": b.ToolUseID, "isError": b.IsError, "parentToolUseId": parent}
			if subs[b.ToolUseID] {
				delete(subs, b.ToolUseID)
				if !b.IsError {
					sum = "Subagente terminó"
				}
				if r := subResult(b.Content); r != "" {
					p["result"] = r
				}
			}
			out = append(out, Event{Type: "tool.finished", Summary: sum, Payload: p})
		}
		return out, nil, nil
	case "rate_limit_event":
		if l.RateLimitInfo == nil {
			return nil, nil, nil
		}
		w := l.RateLimitInfo.UnifiedWindows
		parts := []string{}
		if v, ok := w["five_hour"]; ok {
			parts = append(parts, fmt.Sprintf("ventana 5 h: %.0f %%", v.Utilization*100))
		}
		if v, ok := w["seven_day"]; ok {
			parts = append(parts, fmt.Sprintf("7 días: %.0f %%", v.Utilization*100))
		}
		if len(parts) == 0 {
			return nil, nil, nil
		}
		return []Event{{Type: "agent.limits", Summary: "Uso del plan · " + strings.Join(parts, " · "),
			Payload: map[string]any{"windows": w}}}, nil, nil
	case "result":
		res := &Result{SessionID: l.SessionID, CostUSD: l.TotalCostUSD, Turns: l.NumTurns,
			IsError: l.IsError || l.Subtype != "success", Text: l.Result, Structured: l.StructuredOutput}
		if string(res.Structured) == "null" {
			res.Structured = nil
		}
		res.Denied = denials(l.PermissionDenials)
		sum := fmt.Sprintf("Agente terminó · %d turnos · ~US$%.2f (estimado)", l.NumTurns, l.TotalCostUSD)
		if res.IsError {
			sum = fmt.Sprintf("Agente terminó con error (%s)", l.Subtype)
		}
		return []Event{{Type: "agent.finished", Summary: sum, Payload: map[string]any{
			"subtype": l.Subtype, "isError": res.IsError, "turns": l.NumTurns, "costUsd": l.TotalCostUSD,
			"result": l.Result, "permissionDenials": len(l.PermissionDenials)}}}, res, nil
	}
	return nil, nil, nil
}

// denials resume las acciones que Claude Code negó por falta de permiso. En modo
// headless nadie puede aprobarlas, así que el agente se queda sin ellas.
func denials(raw []json.RawMessage) []string {
	seen := map[string]bool{}
	var out []string
	for _, d := range raw {
		var v struct {
			ToolName  string          `json:"tool_name"`
			ToolInput json.RawMessage `json:"tool_input"`
		}
		if json.Unmarshal(d, &v) != nil || v.ToolName == "" {
			continue
		}
		s := toolSummary(v.ToolName, v.ToolInput)
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func toolSummary(name string, input json.RawMessage) string {
	var m map[string]any
	_ = json.Unmarshal(input, &m)
	for _, k := range []string{"skill", "description", "file_path", "command", "pattern", "path", "url", "prompt"} {
		if v, ok := m[k].(string); ok && v != "" {
			return name + " · " + clip(v, 140)
		}
	}
	return name
}

func resultText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var blocks []struct {
		Text string `json:"text"`
	}
	if json.Unmarshal(raw, &blocks) == nil {
		parts := make([]string, 0, len(blocks))
		for _, b := range blocks {
			parts = append(parts, b.Text)
		}
		return strings.Join(parts, " ")
	}
	return string(raw)
}

func clip(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
