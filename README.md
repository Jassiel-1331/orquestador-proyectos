# RepoHive

_Antes llamado Mission Control._

Aplicación de escritorio local para delegar tareas de código a un **equipo de agentes de IA**.
Cada tarea corre en un **git worktree aislado** y pasa por un equipo que trabaja solo:

```
Planificador → Programador → Pruebas → Revisor → Tú
                    ↑            │          │
                    └── devuelve ┴──────────┘   (hasta N correcciones automáticas)
```

- **Planificador** (opcional): explora el repo en solo lectura y entrega un plan estructurado.
- **Programador**: edita el código en el worktree; continúa su misma sesión en cada corrección.
- **Pruebas** (si el proyecto tiene comando): si fallan, el trabajo vuelve al programador con la salida.
- **Revisor** (opcional): lee el diff frente a la tarea y aprueba o pide cambios concretos.
- **Tú**: revisas al final y decides: aprobar y fusionar, devolver con comentarios o descartar.

Si la tarea o tu diseño lo piden, el planificador elige **skills** de Claude Code (del
repositorio, personales o del catálogo de plugins) y el programador las sigue; las del catálogo
se cargan solo para ese intento, sin instalarlas. Se ajusta por proyecto (RN-08).

![Arquitectura final](docs/entrega-final/arquitectura_final.png)

## Documentación

| | |
|---|---|
| [specs/](specs/README.md) | Outcome, arquitectura, reglas de negocio, API, criterios de aceptación, modelo de datos y AI Development Log |
| [CHANGELOG.md](CHANGELOG.md) | Historial de versiones |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Flujo issue → rama → PR → CI y convención de commits humano/agente |
| [CLAUDE.md](CLAUDE.md) y [.claude/skills](.claude/skills) | Contexto y tareas recurrentes para agentes |
| [docs/](docs) | Charter, investigación, entrega previa y entrega final |

## Interfaz

- **Carriles (swimlanes)**: una fila por rol y una columna por paso, en orden. Los traspasos se
  dibujan como flechas; las devoluciones, como flechas rojas curvas hacia el programador.
- **Figuras animadas por agente** (constelación, engranajes, anillo, radar, trayectoria, sonar
  para subagentes, orbe para el proyecto). La forma dice quién es; el movimiento dice qué hace:
  en cola respira · analizando orbita · ejecutando gira y fluye · validando oscila ·
  devuelto se sacude · completado se asienta. Cada fase tiene además etiqueta y color.
- **Inspector**: resumen de lo que entregó cada agente (plan, archivos, pruebas, veredicto),
  actividad paso a paso y diff. Ahí está tu decisión final.
- **Tareas desde documentos**: al crear una tarea puedes cargar un PDF, TXT, Markdown o imagen.
  Claude lo lee junto con el repositorio (solo lectura) y propone una o varias tareas con objetivo
  y criterios; el documento queda como referencia que el equipo consulta (`--add-dir`).
  Los archivos de Word hay que guardarlos antes como PDF.
- **Proyectos sin preparar nada a mano**: al registrar una carpeta que aún no es un repositorio git
  (o no tiene commits), RepoHive hace `git init`, crea un `.gitignore` básico (sin
  `node_modules` ni `.env`) y el commit inicial. También puedes **empezar desde cero**: describes
  qué quieres construir, se crea la carpeta con su repositorio y la primera tarea para el equipo.
- **Levantar el proyecto**: detecta el tipo de proyecto (Node/Vite/Next, Go, Python, Rust, .NET o
  HTML estático), incluso dentro de una subcarpeta; instala dependencias si faltan, arranca el
  servidor de desarrollo, muestra la salida y la URL para abrirla en el navegador. En una entrega
  pendiente de revisión, «Probar esta versión» levanta la copia del equipo antes de aprobarla.
  El comando se puede fijar en Ajustes.
- **Modo sencillo**: lenguaje llano, sin detalles técnicos (costos, herramientas, ramas).
- **Tema claro/oscuro** y `prefers-reduced-motion`. Fuentes incluidas (sin red).

Para diseñar sin el backend: `npm --prefix frontend run dev` y abrir
`http://localhost:9245/?demo` (backend simulado; no se incluye en la compilación).

## Stack

| Parte | Tecnología |
|---|---|
| Escritorio | Wails v3 (WebView2 en Windows) |
| Interfaz | Svelte 5 + TypeScript + Vite |
| Núcleo | Go 1.27 |
| Persistencia | SQLite (`modernc.org/sqlite`, sin CGO) |
| Agente | Claude Code CLI headless (`claude -p --output-format stream-json`, `--json-schema` para plan y revisión) |

## Estructura

```
main.go                 arranque de Wails, ventana y servicios
service.go              fachada expuesta a la interfaz (MissionService)
internal/store          SQLite: proyectos, tareas, ejecuciones, pasos del equipo, eventos (append-only)
internal/runner         el equipo: worktree → plan → programación → pruebas → revisión → tú
internal/claude         adaptador de Claude Code: argumentos y parseo del stream
internal/skills         busca skills (repositorio, personales, catálogo) y prepara el plugin temporal
internal/gitx           operaciones git (worktree, diff, merge)
internal/projectx       detección del tipo de proyecto y preparación del repositorio (git init, commit inicial)
internal/preview        levantar el proyecto o un worktree: proceso, salida y URL
internal/procx          procesos sin consola y cancelación del árbol de procesos
internal/mcpserver      servidor MCP (Streamable HTTP en 127.0.0.1) y puente stdio `missioncontrol mcp`
mcp.go                  conecta el servidor MCP con MissionService
frontend/src            interfaz: flow/ (carriles, tarjetas, inspector), lib/ (figuras, roles, api)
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
$env:MC_E2E='1'; go test ./internal/runner -run TestEndToEnd -v   # equipo real con Claude haiku (~US$0.02)
```

Los datos se guardan en `%APPDATA%\MissionControl` (base de datos y worktrees).
Se puede cambiar con la variable `MISSIONCONTROL_DATA`.

## Servidor MCP

Mientras la app está abierta, expone un servidor MCP en `http://127.0.0.1:47821/mcp` (solo
loopback; cambia la dirección con `MC_MCP_ADDR`). Desde Claude Code u otro cliente MCP se
pueden consultar proyectos y delegar tareas al equipo, y lo que se pide aparece en vivo en
el lienzo de la app.

| Herramienta | Qué hace |
|---|---|
| `list_projects` | Proyectos con su repositorio, rama base y tareas por estado |
| `list_tasks` | Tareas de un proyecto y su estado |
| `create_task` | Crea una tarea; con `start: true` el equipo empieza en un worktree aislado |
| `start_task` | Pone al equipo a trabajar en una tarea (un intento nuevo) |
| `task_status` | Último intento: rol en curso, pasos y si espera a una persona |

Aprobar y fusionar **no** se expone: esa decisión es siempre de una persona en la app.

Registrarlo en Claude Code (elige una):

```powershell
claude mcp add --transport http mission-control http://127.0.0.1:47821/mcp
```

```powershell
claude mcp add mission-control -- "C:\ruta\a\missioncontrol.exe" mcp
```

La segunda usa stdio: `missioncontrol.exe mcp` reenvía cada mensaje a la app abierta (si no
lo está, responde con un error que lo explica). Sirve también para Claude Desktop.

## Límites actuales

- Un solo proveedor de agentes (Claude Code); máximo 2 ejecuciones simultáneas y 40 turnos por agente.
- El programador corre con `--permission-mode acceptEdits`: edita archivos del worktree, pero los
  comandos de shell que requieren aprobación se le deniegan; las pruebas las ejecuta RepoHive.
  Planificador y revisor no pueden editar ni ejecutar comandos.
- Para fusionar, el repositorio principal debe estar en la rama base y sin cambios sin confirmar.
- Al cerrar la app, las ejecuciones en curso se detienen (se marcan como interrumpidas al reabrir).

## Autoría

Proyecto final de **Tópicos Especiales II** (Prof. Regis Rivera, UTP), diciembre de 2026.
Autor: **Einer Mosquera** (grupo 1GS-242).

Cómo se repartió el trabajo:

| Persona | Agente (Claude Code) |
|---|---|
| Definió el problema, el alcance y las prioridades (rúbrica primero) | Investigó, propuso la arquitectura y escribió el código, las pruebas y la documentación |
| Diseñó la interfaz a partir de un mockup propio y dio la retroalimentación visual | Verificó cada cambio (pruebas, CI, navegador, app real) |
| Aprueba las entregas: las fusiones de tareas en RepoHive llevan su firma (`Approved-by`) | Sus commits llevan los trailers `Agent: Claude Code` y `Co-Authored-By`; sus PRs, la etiqueta `agente` |

Detalle por fecha, con decisiones e incidentes: [AI Development Log](specs/ai-log.md).
