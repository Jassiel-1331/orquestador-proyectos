package runner

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"missioncontrol/internal/claude"
	"missioncontrol/internal/procx"
)

// DocExts son los formatos que Claude Code sabe leer directamente.
var DocExts = []string{".pdf", ".txt", ".md", ".markdown", ".png", ".jpg", ".jpeg"}

const maxDocBytes = 30 << 20

// TaskDraft es una tarea propuesta a partir de un documento.
type TaskDraft struct {
	Title      string `json:"title"`
	Goal       string `json:"goal"`
	Acceptance string `json:"acceptance"`
}

// DraftResult reúne las tareas propuestas y lo que el analista quiere comentar.
type DraftResult struct {
	Tasks   []TaskDraft `json:"tasks"`
	Notes   string      `json:"notes"`
	CostUSD float64     `json:"costUsd"`
}

const draftSchema = `{"type":"object","properties":{` +
	`"tareas":{"type":"array","minItems":1,"maxItems":8,"items":{"type":"object","properties":{` +
	`"titulo":{"type":"string"},"objetivo":{"type":"string"},"criterios":{"type":"string"}},` +
	`"required":["titulo","objetivo","criterios"]}},` +
	`"observaciones":{"type":"string"}},"required":["tareas","observaciones"]}`

// ValidateDoc comprueba que el documento exista, sea de un formato legible y no sea enorme.
func ValidateDoc(path string) (string, error) {
	path = filepath.Clean(strings.TrimSpace(path))
	if !filepath.IsAbs(path) {
		return "", errors.New("la ruta del documento debe ser absoluta")
	}
	fi, err := os.Stat(path)
	if err != nil || fi.IsDir() {
		return "", errors.New("no se encontró el documento")
	}
	if fi.Size() > maxDocBytes {
		return "", errors.New("el documento es demasiado grande (máximo 30 MB)")
	}
	ext := strings.ToLower(filepath.Ext(path))
	for _, e := range DocExts {
		if e == ext {
			return path, nil
		}
	}
	if ext == ".docx" || ext == ".doc" {
		return "", errors.New("los documentos de Word no se pueden leer directamente: guárdalo como PDF")
	}
	return "", fmt.Errorf("formato %q no admitido (usa PDF, TXT, Markdown o imagen)", ext)
}

// DraftFromDocument pide a Claude que lea el documento junto con el repositorio
// del proyecto y proponga tareas. Es una consulta de solo lectura: no crea nada.
func (r *Runner) DraftFromDocument(projectID, doc, hint string) (DraftResult, error) {
	doc, err := ValidateDoc(doc)
	if err != nil {
		return DraftResult{}, err
	}
	proj, err := r.st.GetProject(projectID)
	if err != nil {
		return DraftResult{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	opts := claude.Options{MaxTurns: 16, Model: proj.Model, ReadOnly: true, JSONSchema: draftSchema,
		AddDirs: []string{filepath.Dir(doc)}}
	cmd := procx.Command(ctx, proj.RepoPath, "claude", claude.Args(opts)...)
	cmd.Stdin = strings.NewReader(draftPrompt(doc, hint))
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return DraftResult{}, err
	}
	var stderr strings.Builder
	cmd.Stderr = &limitWriter{w: &stderr, n: 4000}
	if err := cmd.Start(); err != nil {
		return DraftResult{}, fmt.Errorf("no se pudo iniciar Claude Code: %w", err)
	}
	var res *claude.Result
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	for sc.Scan() {
		if _, rr, perr := claude.Parse(sc.Bytes()); perr == nil && rr != nil {
			res = rr
		}
	}
	werr := cmd.Wait()
	if ctx.Err() == context.DeadlineExceeded {
		return DraftResult{}, errors.New("el análisis del documento tardó demasiado")
	}
	if res == nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" && werr != nil {
			msg = werr.Error()
		}
		return DraftResult{}, errors.New("Claude no devolvió resultado: " + clip(msg, 300))
	}
	if res.IsError || res.Structured == nil {
		return DraftResult{}, errors.New("no se pudieron proponer tareas: " + clip(res.Text, 300))
	}
	var out struct {
		Tareas []struct {
			Titulo, Objetivo, Criterios string
		} `json:"tareas"`
		Observaciones string `json:"observaciones"`
	}
	if err := json.Unmarshal(res.Structured, &out); err != nil {
		return DraftResult{}, fmt.Errorf("respuesta inesperada: %w", err)
	}
	dr := DraftResult{Notes: strings.TrimSpace(out.Observaciones), CostUSD: res.CostUSD, Tasks: []TaskDraft{}}
	for _, t := range out.Tareas {
		if strings.TrimSpace(t.Titulo) == "" {
			continue
		}
		dr.Tasks = append(dr.Tasks, TaskDraft{Title: strings.TrimSpace(t.Titulo), Goal: strings.TrimSpace(t.Objetivo),
			Acceptance: strings.TrimSpace(t.Criterios)})
	}
	if len(dr.Tasks) == 0 {
		return dr, errors.New("el documento no produjo tareas")
	}
	return dr, nil
}
