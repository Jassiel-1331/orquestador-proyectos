# CLAUDE.md

Contexto para agentes (Claude Code) que trabajen en este repositorio.

## Qué es

Mission Control: app de escritorio (Wails v3 + Svelte 5 + Go) que orquesta un equipo de
agentes de Claude Code (planificador → programador → pruebas → revisor → persona) sobre
worktrees de git. Specs en [`specs/`](specs/README.md); reglas de negocio con IDs `RN-xx` en
[`specs/business-rules.md`](specs/business-rules.md).

## Idioma y estilo

- Todo en **español**: interfaz, mensajes de error, comentarios, commits, issues y PRs.
- Mensajes para personas sin jerga ("el repositorio tiene cambios sin confirmar…").
- Interfaz: **sin bordes ni franjas de color en tarjetas**; la fase la indica la animación.

## Comandos

```powershell
go vet ./... ; go test -count=1 ./internal/...   # pruebas (las e2e se saltan sin MC_E2E=1)
cd frontend ; npm run check ; npm run build       # svelte-check y build de la interfaz
wails3 dev                                        # desarrollo con recarga
wails3 generate bindings -clean=true -ts          # tras cambiar métodos de MissionService
```

Los bindings devuelven arrays como `T[] | null`: en la interfaz usa `?? []`.
Para probar la interfaz sin backend, `frontend/src/lib/demo.ts` simula el servicio.

## Estructura

- `service.go`: fachada de la interfaz. `mcp.go`: adaptador del servidor MCP.
- `internal/runner`: el equipo (pipeline, prompts, mensajes de commit en `commits.go`).
- `internal/claude`: argumentos del CLI por rol y parseo del stream.
- `internal/gitx`, `internal/projectx`, `internal/preview`, `internal/mcpserver`, `internal/store`, `internal/procx`.

## Reglas que no se rompen

- Nada se fusiona sin una persona (RN-10). No expongas aprobar/fusionar por MCP ni por otra vía.
- Planificador y revisor son de solo lectura (RN-02). Las pruebas las ejecuta la app (RN-03).
- La app nunca lee credenciales (RN-50). No subas `.env`, claves ni bases de datos.
- Procesos en Windows: usa `procx` (sin ventana, cancela el árbol de procesos).
- Migraciones de SQLite solo añadiendo columnas con `addColumn`.

## Flujo de trabajo

Issue → rama (`feat/`, `fix/`, `docs/`, `ci/`, `test/`) → PR con CI → fusión. Commits en
Conventional Commits en español. Commits hechos por un agente llevan los trailers
`Agent: Claude Code` y `Co-Authored-By: …` (ver [CONTRIBUTING.md](CONTRIBUTING.md)); PRs con la
etiqueta `agente` o `humano`. Actualiza `CHANGELOG.md` y, si cambia una regla, `specs/`.
