# Mission Control

Aplicación de escritorio local para delegar tareas de código a agentes de IA.
Cada tarea corre en un **git worktree aislado**, el agente (Claude Code) trabaja solo,
se ejecutan las pruebas del proyecto y el usuario **revisa el diff al final** para
aprobar (fusionar), devolver con comentarios o descartar.

## Stack

| Parte | Tecnología |
|---|---|
| Escritorio | Wails v3 (WebView2 en Windows) |
| Interfaz | Svelte 5 + TypeScript + Vite |
| Núcleo | Go 1.27 |
| Persistencia | SQLite (`modernc.org/sqlite`, sin CGO) |
| Agente | Claude Code CLI en modo headless (`claude -p --output-format stream-json`) |

## Estructura

```
main.go                 arranque de Wails, ventana y servicios
service.go              fachada expuesta a la interfaz (MissionService)
internal/store          SQLite: proyectos, tareas, ejecuciones, eventos (append-only)
internal/runner         supervisor: worktree → agente → pruebas → revisión → fusión
internal/claude         adaptador de Claude Code: argumentos y parseo del stream
internal/gitx           operaciones git (worktree, diff, merge)
internal/procx          procesos sin consola y cancelación del árbol de procesos
frontend/src            interfaz (provisional, neutra hasta tener el diseño final)
docs/                   charter, investigación y propuestas de arquitectura
```

## Requisitos

- Go 1.27+, Node 20+, CLI de Wails v3: `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`
- Git y Claude Code instalados y con sesión iniciada (`claude` en el PATH)

## Comandos

```powershell
wails3 dev            # desarrollo con recarga
wails3 build          # genera bin\missioncontrol.exe
go test ./internal/...                     # pruebas unitarias
$env:MC_E2E='1'; go test ./internal/runner -run TestEndToEnd -v   # flujo real con Claude (consume cuota)
```

Los datos se guardan en `%APPDATA%\MissionControl` (base de datos y worktrees).
Se puede cambiar con la variable `MISSIONCONTROL_DATA`.

## Límites actuales

- Un solo agente (Claude Code); máximo 2 ejecuciones simultáneas y 40 turnos por ejecución.
- El agente corre con `--permission-mode acceptEdits`: puede editar archivos del worktree,
  pero los comandos de shell que requieren aprobación se le deniegan. Las pruebas las
  ejecuta Mission Control con el comando configurado en el proyecto.
- Para fusionar, el repositorio principal debe estar en la rama base y sin cambios sin confirmar.
- Al cerrar la app, las ejecuciones en curso se detienen.
