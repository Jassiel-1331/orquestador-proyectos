package preview

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

type rec struct {
	mu    sync.Mutex
	lines []string
	last  Status
}

func (r *rec) PreviewStatus(s Status) { r.mu.Lock(); r.last = s; r.mu.Unlock() }
func (r *rec) PreviewLine(l Line)     { r.mu.Lock(); r.lines = append(r.lines, l.Text); r.mu.Unlock() }

func TestStaticServer(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("<h1>cine</h1>"), 0o644)
	m := New(&rec{})
	st, err := m.Start("p1", dir, "", true)
	if err != nil || st.State != "running" || st.URL == "" {
		t.Fatalf("estado: %+v %v", st, err)
	}
	res, err := http.Get(st.URL)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(b), "cine") {
		t.Fatalf("respuesta: %q", b)
	}
	m.Stop("p1")
	if m.Get("p1").State != "stopped" {
		t.Fatal("debe quedar detenido")
	}
}

func TestCommandDetectsURLAndStops(t *testing.T) {
	// Un "servidor" que anuncia su URL con colores ANSI y se queda esperando.
	line := "echo \x1b[32m  Local:   http://localhost:5173/\x1b[0m && ping -n 30 127.0.0.1 > nul"
	if runtime.GOOS != "windows" {
		line = `printf '\033[32m  Local:   http://localhost:5173/\033[0m\n'; sleep 30`
	}
	r := &rec{}
	m := New(r)
	if _, err := m.Start("p2", t.TempDir(), line, false); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for m.Get("p2").URL == "" && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	st := m.Get("p2")
	if st.URL != "http://localhost:5173/" || st.State != "running" {
		t.Fatalf("estado: %+v", st)
	}
	m.Stop("p2")
	if s := m.Get("p2").State; s != "stopped" {
		t.Fatalf("tras detener: %q", s)
	}
}

func TestNoCommand(t *testing.T) {
	m := New(&rec{})
	if _, err := m.Start("p3", t.TempDir(), "", false); err == nil {
		t.Fatal("sin comando ni sitio estático debe fallar con un mensaje claro")
	}
}
