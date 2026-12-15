# Modelo de datos

SQLite (driver `modernc.org/sqlite`, sin CGO) en `%APPDATA%\MissionControl\missioncontrol.db`
(o `MISSIONCONTROL_DATA`). Esquema en `internal/store/store.go`; las columnas añadidas después
de la primera versión se migran con `addColumn` al abrir la base.

## Diagrama entidad-relación

```mermaid
erDiagram
  PROJECTS ||--o{ TASKS : tiene
  TASKS ||--o{ RUNS : "intentos"
  RUNS ||--o{ STEPS : "pasos del equipo"
  RUNS ||--o{ EVENTS : "historial"
  STEPS |o--o{ EVENTS : "agrupa"

  PROJECTS {
    text id PK
    text name
    text repo_path UK
    text base_branch
    text test_command
    text run_command
    text skills "catalogo | instaladas | no (RN-08)"
    int allow_web "internet para el programador (RN-09)"
    int use_planner
    int use_reviewer
    int max_fixes
    text model
    text created_at
  }
  TASKS {
    text id PK
    text project_id FK
    text title
    text goal
    text acceptance
    text reference
    text status
    text created_at
    text updated_at
  }
  RUNS {
    text id PK
    text task_id FK
    text project_id
    int attempt
    text status
    text stage
    text branch
    text worktree_path
    text base_commit
    text session_id
    text feedback
    real cost_usd
    int turns
    text error
    text diff_stat
    text merge_commit
    text started_at
    text finished_at
  }
  STEPS {
    text id PK
    text run_id FK
    int seq
    text role
    int iteration
    text status
    text title
    text summary
    text detail
    text session_id
    real cost_usd
    int turns
    text started_at
    text finished_at
  }
  EVENTS {
    int id PK
    text run_id
    text step_id
    text task_id
    text project_id
    text type
    text at
    text summary
    text payload
  }
```

## Tablas

| Tabla | Qué guarda | Notas |
|---|---|---|
| `projects` | Repositorio registrado y ajustes del equipo | `repo_path` único; `max_fixes` 0–5 |
| `tasks` | Trabajo a delegar | Se borra en cascada con el proyecto |
| `runs` | Un intento del equipo sobre una tarea | `attempt` crece por tarea; `merge_commit` al aprobar |
| `steps` | Una tarjeta del carril: un rol en una iteración | `detail` es JSON (plan, veredicto, salida de pruebas, fusión) |
| `events` | Historial append-only | Índices por `(run_id, id)` y `(project_id, id)` |

## Estados

| Entidad | Valores |
|---|---|
| Tarea | `pendiente`, `ejecutando`, `revision`, `fallida`, `completada` |
| Intento | `ejecutando`, `revision`, `fallida`, `aprobada`, `descartada`, `cancelada`, `interrumpida` |
| Paso | `running`, `ok`, `returned`, `failed`, `warn`, `waiting`, `canceled`, `interrupted` |
| Rol | `plan`, `implement`, `test`, `review`, `human` |

```mermaid
stateDiagram-v2
  [*] --> pendiente
  pendiente --> ejecutando: StartTask
  ejecutando --> revision: pasa pruebas y revisión
  ejecutando --> fallida: pruebas siguen fallando / cancelada / app cerrada
  revision --> ejecutando: ReturnRun (comentarios)
  revision --> completada: ApproveRun (fusión)
  revision --> pendiente: DiscardRun
  fallida --> ejecutando: StartTask (nuevo intento)
  completada --> [*]
```
