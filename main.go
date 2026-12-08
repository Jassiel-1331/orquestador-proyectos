package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"missioncontrol/internal/preview"
	"missioncontrol/internal/runner"
	"missioncontrol/internal/store"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dir := dataDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Fatal(err)
	}
	st, err := store.Open(filepath.Join(dir, "missioncontrol.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	rn := runner.New(st, wailsEmitter{}, dir, runner.Config{MaxConcurrent: 2, MaxTurns: 40})
	prev := preview.New(wailsEmitter{})
	if err := rn.Recover(); err != nil {
		log.Printf("recuperación: %v", err)
	}
	repairBaseBranches(st)

	app := application.New(application.Options{
		Name:        "Mission Control",
		Description: "Orquestador local de proyectos con agentes de IA",
		Services: []application.Service{
			application.NewService(&MissionService{st: st, run: rn, prev: prev}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		// Al cerrar, detener lo que se levantó y los agentes en curso (quedan como canceladas).
		OnShutdown: func() {
			prev.StopAll()
			rn.Shutdown()
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Mission Control",
		Width:            1280,
		Height:           820,
		MinWidth:         900,
		MinHeight:        600,
		BackgroundColour: application.NewRGB(250, 250, 249),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
