# API

RepoHive no tiene API web pública. Expone tres superficies:

1. **Servicio de la app** (`MissionService`): métodos Go que Wails enlaza a la interfaz
   (bindings TypeScript generados en `frontend/bindings`).
2. **Eventos en vivo**: el núcleo los emite y la interfaz los escucha.
3. **Servidor MCP**: para clientes externos (Claude Code, Claude Desktop).

## 1. Servicio (`service.go`)

| Método | Descripción |
|---|---|
| `Status() SystemStatus` | Si Claude Code está instalado y su versión |
| `PickFolder()`, `PickParentFolder()`, `PickDocument()` | Diálogos nativos |
| `InspectRepo(path) RepoInfo` | Raíz, rama, si es repo, si tiene commits y stack detectado |
| `DefaultProjectsDir() string` | Carpeta sugerida para proyectos nuevos |
| `ListProjects() []ProjectSummary` | Proyectos con tareas por estado y último evento |
| `GetProject(id)`, `UpdateProject(p)`, `DeleteProject(id)` | CRUD de proyecto |
| `CreateProject(name, path, baseBranch, testCommand, runCommand) Project` | Registra una carpeta (la prepara si hace falta, RN-30) |
| `CreateNewProject(parent, name, description, start) NewProjectResult` | Proyecto desde cero (RN-31) |
| `DetectCommands(projectID) Detection` | Comandos de pruebas, levantar e instalación detectados |
| `ListSkills(projectID) Inventory` | Skills instaladas (repositorio y personales) y del catálogo de plugins (RN-08) |
| `ListTasks(projectID)`, `CreateTask(...)`, `UpdateTask(...)`, `DeleteTask(id)` | CRUD de tareas |
| `DraftTasksFromDocument(projectID, path, hint) DraftResult` | Propone tareas a partir de un PDF/Markdown/imagen |
| `StartTask(taskID) Run` | Nuevo intento (worktree + equipo) |
| `ListRuns(taskID)`, `ListSteps(runID)`, `ListEvents(runID)` | Historial de un intento |
| `CancelRun(runID)` | Detiene el intento en curso |
| `ApproveRun(runID)` | Commit del agente + fusión firmada (RN-10, RN-22) |
| `ReturnRun(runID, feedback) Run` | Devuelve al equipo con comentarios (RN-11, RN-12) |
| `DiscardRun(runID)` | Borra worktree y rama |
| `GetDiff(runID) string` | Diff del intento (o de su fusión si ya se aprobó) |
| `StartPreview(projectID, runID) preview.Status` | Levanta el proyecto o el worktree de un intento |
| `StopPreview(key)`, `GetPreview(key)` | Control de la vista previa |
| `OpenURL(url)` | Abre una URL `http(s)` en el navegador del sistema |

## 2. Eventos en vivo (Wails)

| Evento | Carga | Cuándo |
|---|---|---|
| `mc:event` | `store.Event` | Cada evento del historial (ver tipos abajo) |
| `mc:changed` | `{projectId, taskId, runId}` | Cambió el estado de una tarea o intento: la interfaz recarga |
| `mc:preview` | `preview.Status` | Cambió una vista previa (arrancando, en marcha + URL, detenida, fallida) |
| `mc:preview-line` | `{key, text}` | Nueva línea de salida del proceso levantado |

Tipos de `store.Event.type`:

| Origen | Tipos |
|---|---|
| Intento | `run.started`, `run.review`, `run.approved`, `run.returned`, `run.discarded`, `run.failed`, `run.canceled`, `run.interrupted` |
| Equipo | `handoff.returned` (pruebas/revisor → programador), `test.started`, `test.finished` |
| Agente (stream de Claude Code) | `agent.started`, `agent.message`, `tool.started`, `tool.finished`, `agent.delegated` (subagente), `agent.limits`, `agent.finished` |
| Permisos | `agent.denied`: acciones que Claude Code le negó al programador (`payload.denied`, también en `Detail.denied`) (RN-09) |
| Skills | `skills.selected` (el planificador eligió), `skills.loaded` (el programador las sigue), `skills.error` (no se pudo preparar el catálogo) |

`tool.started` y `agent.delegated` llevan `toolUseId` y `parentToolUseId` en `payload`, con
lo que la interfaz reconstruye qué subagente hizo cada acción. Cuando termina un subagente, su
`tool.finished` lleva además `result`: lo que le devolvió al agente que lo lanzó (hasta 600
caracteres, sin identificadores ni consumo).
`agent.started` lleva `skills`: las que el agente tiene disponibles según el CLI. El plan
(`Detail.plan`) lleva `skills: [{nombre, motivo, fuente}]`, con `fuente` `instalada` o `catalogo`.

## 3. Servidor MCP

- **Transporte:** Streamable HTTP (`POST http://127.0.0.1:47821/mcp`, respuestas
  `application/json`; notificaciones → `202`). Dirección configurable con `MC_MCP_ADDR`.
- **Puente stdio:** `missioncontrol.exe mcp` (un mensaje JSON-RPC por línea).
- **Protocolo:** JSON-RPC 2.0; versiones `2025-06-18`, `2025-03-26`, `2024-11-05`.
- **Métodos:** `initialize`, `ping`, `tools/list`, `tools/call`.

| Herramienta | Argumentos | Resultado |
|---|---|---|
| `list_projects` | — | `projects[]: {id, name, repoPath, baseBranch, taskCounts}` |
| `list_tasks` | `project_id` | `tasks[]: {id, projectId, title, status, goal}` |
| `create_task` | `project_id`, `title`, `goal`, `acceptance?`, `start?` | `task`, y `run` si `start=true` |
| `start_task` | `task_id` | `run: {id, attempt, status, stage, branch, costUsd}` |
| `task_status` | `task_id` | `state`, `run`, `steps[]: {role, iteration, status, summary}`, `needsHuman` |

Los errores de una herramienta vuelven como resultado con `isError: true` y `{error}`; los
errores de protocolo, como error JSON-RPC (`-32700`, `-32600`, `-32601`, `-32602`). Si la app
está cerrada, el puente stdio responde `-32000` explicándolo.

Registro en Claude Code:

```powershell
claude mcp add --transport http mission-control http://127.0.0.1:47821/mcp
```
