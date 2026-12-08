package main

import (
	"context"
	"fmt"
	"os"

	"missioncontrol/internal/mcpserver"
	"missioncontrol/internal/store"
)

// mcpBackend adapta MissionService al servidor MCP y avisa a la interfaz de lo que
// crea un cliente externo, para que aparezca al instante en la app.
type mcpBackend struct{ *MissionService }

func (b mcpBackend) CreateTask(projectID, title, goal, acceptance, reference string) (store.Task, error) {
	if _, err := b.st.GetProject(projectID); err != nil {
		return store.Task{}, fmt.Errorf("no existe el proyecto %q (usa list_projects)", projectID)
	}
	t, err := b.MissionService.CreateTask(projectID, title, goal, acceptance, reference)
	if err == nil {
		wailsEmitter{}.Changed(projectID, t.ID, "")
	}
	return t, err
}

func (b mcpBackend) ListTasks(projectID string) ([]store.Task, error) {
	if _, err := b.st.GetProject(projectID); err != nil {
		return nil, fmt.Errorf("no existe el proyecto %q (usa list_projects)", projectID)
	}
	return b.MissionService.ListTasks(projectID)
}

// runMCPBridge atiende `missioncontrol mcp`: un cliente MCP por stdio (Claude Code,
// Claude Desktop) se conecta así con la app abierta.
func runMCPBridge() int {
	if err := mcpserver.Bridge(context.Background(), mcpserver.URL(mcpserver.Addr()), os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "mcp:", err)
		return 1
	}
	return 0
}
