package mcpserver

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// DefaultAddr es donde escucha la app. Se puede cambiar con MC_MCP_ADDR.
const DefaultAddr = "127.0.0.1:47821"

// Addr devuelve la dirección configurada para el servidor MCP.
func Addr() string {
	if a := strings.TrimSpace(os.Getenv("MC_MCP_ADDR")); a != "" {
		return a
	}
	return DefaultAddr
}

// URL devuelve el endpoint MCP para addr.
func URL(addr string) string { return "http://" + addr + "/mcp" }

const maxBody = 1 << 20

// Handler implementa el transporte Streamable HTTP de MCP sin flujo SSE: cada POST
// recibe su respuesta como application/json. Rechaza peticiones con Origin ajeno
// (protección contra DNS rebinding desde páginas web).
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mcp" {
			http.NotFound(w, r)
			return
		}
		if !localOrigin(r.Header.Get("Origin")) {
			http.Error(w, "origen no permitido", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodPost {
			// Sin flujo SSE de notificaciones del servidor ni sesiones que cerrar.
			w.Header().Set("Allow", "POST")
			http.Error(w, "solo POST", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, maxBody))
		if err != nil {
			http.Error(w, "no se pudo leer la petición", http.StatusBadRequest)
			return
		}
		out := s.Handle(body)
		if out == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(out)
	})
}

func localOrigin(origin string) bool {
	if origin == "" {
		return true // clientes que no son navegadores (Claude Code, curl)
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	switch u.Hostname() {
	case "localhost", "127.0.0.1", "::1", "wails.localhost":
		return true
	}
	return false
}

// Listen arranca el servidor HTTP en addr (solo loopback). Devuelve una función para
// detenerlo. Falla si el puerto ya está ocupado (p. ej. otra instancia de la app).
func (s *Server) Listen(addr string) (stop func(), err error) {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return nil, fmt.Errorf("el servidor MCP solo escucha en loopback, no en %q", host)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	srv := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go srv.Serve(ln)
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		srv.Shutdown(ctx)
	}, nil
}

// Bridge conecta un cliente MCP por stdio (un mensaje JSON por línea) con el servidor
// HTTP de la app abierta en endpoint. Si la app no está abierta, responde a cada
// petición con un error que lo explica.
func Bridge(ctx context.Context, endpoint string, in io.Reader, out io.Writer) error {
	client := &http.Client{Timeout: 2 * time.Minute}
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 64*1024), maxBody)
	w := bufio.NewWriter(out)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		resp, err := forward(ctx, client, endpoint, line)
		if err != nil {
			resp = unreachable(line, err)
		}
		if len(resp) > 0 {
			w.Write(bytes.TrimSpace(resp))
			w.WriteByte('\n')
			w.Flush()
		}
	}
	return sc.Err()
}

func forward(ctx context.Context, c *http.Client, endpoint string, msg []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(msg))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	res, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return nil, err
	}
	if res.StatusCode == http.StatusAccepted {
		return nil, nil
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	return body, nil
}

// unreachable construye la respuesta de error para una petición que no llegó a la app.
// Las notificaciones (sin id) no llevan respuesta.
func unreachable(msg []byte, cause error) []byte {
	var req struct {
		ID json.RawMessage `json:"id"`
	}
	if json.Unmarshal(msg, &req) != nil || len(req.ID) == 0 {
		return nil
	}
	return marshal(response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{
		Code:    -32000,
		Message: "Mission Control no está abierto (abre la app y vuelve a intentarlo): " + cause.Error(),
	}})
}
