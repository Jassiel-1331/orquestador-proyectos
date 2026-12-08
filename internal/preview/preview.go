// Package preview levanta un proyecto (su servidor de desarrollo) para verlo funcionar:
// el repositorio principal o el worktree de una ejecución, antes de aprobarla.
// Guarda las últimas líneas de salida y detecta la URL local que anuncia el servidor.
package preview

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"missioncontrol/internal/procx"
)

const maxLines = 300

// Status es la foto de una vista previa. Key es el id del proyecto (repositorio
// principal) o el de la ejecución (su worktree).
type Status struct {
	Key       string   `json:"key"`
	Dir       string   `json:"dir"`
	Command   string   `json:"command"`
	State     string   `json:"state"` // "starting" | "running" | "stopped" | "failed"
	URL       string   `json:"url"`
	Lines     []string `json:"lines"`
	Error     string   `json:"error"`
	StartedAt string   `json:"startedAt"`
}

// Line es una línea nueva de salida (se emite aparte para no reenviar todo el registro).
type Line struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

// Emitter publica cambios hacia la interfaz.
type Emitter interface {
	PreviewStatus(Status)
	PreviewLine(Line)
}

type proc struct {
	st      Status
	cmd     *exec.Cmd
	srv     *http.Server
	stopped bool
	done    chan struct{} // se cierra cuando el proceso termina
}

type Manager struct {
	mu    sync.Mutex
	procs map[string]*proc
	emit  Emitter
}

func New(emit Emitter) *Manager { return &Manager{procs: map[string]*proc{}, emit: emit} }

// Get devuelve el estado actual (State "stopped" si nunca se levantó).
func (m *Manager) Get(key string) Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.procs[key]; ok {
		return p.snapshot()
	}
	return Status{Key: key, State: "stopped", Lines: []string{}}
}

func (p *proc) snapshot() Status {
	s := p.st
	s.Lines = append([]string{}, p.st.Lines...)
	return s
}

// Start lanza command en dir. Si command está vacío y static es true, sirve dir como
// sitio estático con un servidor HTTP propio (sin depender de herramientas externas).
func (m *Manager) Start(key, dir, command string, static bool) (Status, error) {
	m.mu.Lock()
	if p, ok := m.procs[key]; ok && (p.st.State == "starting" || p.st.State == "running") {
		s := p.snapshot()
		m.mu.Unlock()
		return s, nil
	}
	p := &proc{st: Status{Key: key, Dir: dir, Command: command, State: "starting", Lines: []string{}, StartedAt: time.Now().UTC().Format(time.RFC3339)}}
	m.procs[key] = p
	m.mu.Unlock()

	if command == "" {
		if !static {
			return m.fail(p, errors.New("no sé cómo levantar este proyecto: indica el comando en Ajustes (p. ej. npm run dev)"))
		}
		return m.serveStatic(p)
	}

	cmd := procx.Shell(context.Background(), dir, command)
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	if err := cmd.Start(); err != nil {
		pw.Close()
		return m.fail(p, fmt.Errorf("no se pudo ejecutar %q: %w", command, err))
	}
	m.mu.Lock()
	p.cmd, p.done = cmd, make(chan struct{})
	m.mu.Unlock()
	m.addLine(p, "$ "+command)
	m.emit.PreviewStatus(m.Get(key))

	go m.read(p, pr)
	go func() {
		err := cmd.Wait()
		pw.Close()
		m.mu.Lock()
		if p.stopped {
			p.st.State = "stopped"
		} else {
			p.st.State = "failed"
			if err != nil {
				p.st.Error = "el proceso terminó: " + err.Error()
			} else {
				p.st.Error = "el proceso terminó"
			}
		}
		s := p.snapshot()
		m.mu.Unlock()
		close(p.done)
		m.emit.PreviewStatus(s)
	}()
	return m.Get(key), nil
}

func (m *Manager) fail(p *proc, err error) (Status, error) {
	m.mu.Lock()
	p.st.State, p.st.Error = "failed", err.Error()
	s := p.snapshot()
	m.mu.Unlock()
	m.emit.PreviewStatus(s)
	return s, err
}

func (m *Manager) serveStatic(p *proc) (Status, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return m.fail(p, err)
	}
	srv := &http.Server{Handler: http.FileServer(http.Dir(p.st.Dir)), ReadHeaderTimeout: 10 * time.Second}
	url := fmt.Sprintf("http://localhost:%d/", ln.Addr().(*net.TCPAddr).Port)
	m.mu.Lock()
	p.srv = srv
	p.st.State, p.st.URL, p.st.Command = "running", url, "servidor estático de Mission Control"
	p.st.Lines = append(p.st.Lines, "Sirviendo "+p.st.Dir, "Disponible en "+url)
	s := p.snapshot()
	m.mu.Unlock()
	go srv.Serve(ln)
	m.emit.PreviewStatus(s)
	return s, nil
}

var (
	ansi  = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)
	urlRe = regexp.MustCompile(`https?://(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1?\])(?::\d+)?[^\s"'<>]*`)
)

func (m *Manager) read(p *proc, r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	sc.Split(scanLines)
	for sc.Scan() {
		line := strings.TrimRight(ansi.ReplaceAllString(sc.Text(), ""), " \t")
		if strings.TrimSpace(line) == "" {
			continue
		}
		m.addLine(p, line)
	}
}

// addLine guarda la línea y, si anuncia la primera URL local, marca la vista como lista.
func (m *Manager) addLine(p *proc, line string) {
	m.mu.Lock()
	p.st.Lines = append(p.st.Lines, line)
	if len(p.st.Lines) > maxLines {
		p.st.Lines = p.st.Lines[len(p.st.Lines)-maxLines:]
	}
	changed := false
	if p.st.URL == "" && !strings.HasPrefix(line, "$ ") {
		if u := urlRe.FindString(line); u != "" {
			u = strings.Replace(u, "0.0.0.0", "localhost", 1)
			u = strings.TrimRight(u, ".,;)")
			p.st.URL, p.st.State, changed = u, "running", true
		}
	}
	key := p.st.Key
	var s Status
	if changed {
		s = p.snapshot()
	}
	m.mu.Unlock()
	m.emit.PreviewLine(Line{Key: key, Text: line})
	if changed {
		m.emit.PreviewStatus(s)
	}
}

// scanLines separa por \n y también por \r (las barras de progreso reescriben la línea).
func scanLines(data []byte, atEOF bool) (int, []byte, error) {
	for i, b := range data {
		if b == '\n' || b == '\r' {
			return i + 1, data[:i], nil
		}
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

// Stop detiene la vista previa (y todo el árbol de procesos que lanzó).
func (m *Manager) Stop(key string) {
	m.mu.Lock()
	p, ok := m.procs[key]
	if !ok {
		m.mu.Unlock()
		return
	}
	p.stopped = true
	cmd, srv, done := p.cmd, p.srv, p.done
	if srv != nil {
		p.st.State = "stopped"
	}
	m.mu.Unlock()
	if cmd != nil {
		procx.KillTree(cmd)
		// Esperar a que suelte los archivos (p. ej. antes de borrar un worktree).
		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
	}
	if srv != nil {
		srv.Close()
		m.emit.PreviewStatus(m.Get(key))
	}
}

// StopAll detiene todas las vistas previas (al cerrar la app).
func (m *Manager) StopAll() {
	m.mu.Lock()
	keys := make([]string, 0, len(m.procs))
	for k := range m.procs {
		keys = append(keys, k)
	}
	m.mu.Unlock()
	for _, k := range keys {
		m.Stop(k)
	}
}
