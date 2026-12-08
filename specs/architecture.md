# Arquitectura

![Arquitectura final](../docs/entrega-final/arquitectura_final.png)

Fuente editable: [`docs/entrega-final/arquitectura_final.html`](../docs/entrega-final/arquitectura_final.html).
Arquitectura original (entrega previa): [`docs/entrega-previa/02_arquitectura_alto_nivel.png`](../docs/entrega-previa/02_arquitectura_alto_nivel.png).

## Componentes

| Capa | Paquete | Responsabilidad |
|---|---|---|
| Interfaz | `frontend/src` (Svelte 5) | Panel de proyectos, carriles por rol con actividad en vivo, subagentes, inspector, nodo de resultado, vista previa |
| Servicio | `service.go` (`MissionService`) | Fachada que Wails enlaza a la interfaz; valida y traduce a núcleo |
| Equipo | `internal/runner` | Pipeline por intento: worktree → plan → programación → pruebas → revisión → compuerta humana; reintentos y recuperación |
| Agentes | `internal/claude` | Lanza `claude -p --output-format stream-json`, aplica permisos por rol y normaliza el stream a eventos |
| Git | `internal/gitx` | Worktrees, diff, estadísticas por archivo, commits con identidad del agente, fusión |
| Proyecto | `internal/projectx` | Detecta el stack (Node, Go, Rust, Python, .NET, estático) y prepara el repositorio |
| Vista previa | `internal/preview` | Levanta el proyecto o un worktree, captura la salida y detecta la URL |
| MCP | `internal/mcpserver`, `mcp.go` | Servidor MCP (HTTP en loopback) y puente stdio |
| Historial | `internal/store` | SQLite (modernc, sin CGO): proyectos, tareas, intentos, pasos, eventos |
| Procesos | `internal/procx` | Procesos sin ventana y cancelación del árbol de procesos en Windows |

## Flujo de un intento

```mermaid
sequenceDiagram
  actor P as Persona
  participant UI as Interfaz
  participant R as runner
  participant C as Claude Code
  participant G as Git
  P->>UI: crea tarea e inicia
  UI->>R: StartTask
  R->>G: worktree mc/<tarea>-<n> desde la rama base
  R->>C: planificador (solo lectura, JSON)
  C-->>R: plan
  loop hasta MaxFixes
    R->>C: programador (edita el worktree, puede usar subagentes)
    R->>G: ejecuta el comando de pruebas en el worktree
    alt fallan
      R->>C: devuelve al programador con la salida
    end
    R->>C: revisor (solo lectura, veredicto JSON)
    alt pide cambios
      R->>C: devuelve al programador con los hallazgos
    end
  end
  R-->>UI: run.review (compuerta humana)
  P->>UI: prueba (Levantar) y decide
  alt aprueba
    UI->>R: Approve → commit del agente + fusión firmada por la persona
  else devuelve
    UI->>R: ReturnRun(feedback) → nuevo ciclo en el mismo worktree
  end
```

## Qué cambió respecto a la arquitectura original y por qué

| Original (entrega previa) | Final | Por qué |
|---|---|---|
| **Un agente** que implementa | **Equipo con roles**: planificador, programador, pruebas, revisor | Un agente que se revisa a sí mismo no aporta control; separar roles con permisos distintos (plan y revisión solo lectura) da contraste real |
| Estados lineales: pendiente → implementando → probando → revisión → entregada | Carriles por rol con **iteraciones** y devoluciones automáticas (máx. `MaxFixes`) | El trabajo real va y vuelve; el lienzo lo muestra como decisiones en vivo |
| "Copia aislada por tarea" | **Worktree por intento** y commit del agente con trailers; fusión firmada por la persona | Cada intento es reproducible y el historial distingue agente y persona |
| El repositorio debía existir y estar preparado | **Preparar repositorio** o crear el proyecto desde un prompt | Quitar pasos manuales (git init, commit inicial) que bloqueaban a usuarios nuevos |
| La persona revisaba solo el diff | **Vista previa**: levantar el proyecto o el intento y abrirlo en el navegador | Para aprobar hay que ver la app funcionando, no solo leer código |
| Solo se usaba desde la app | **Servidor MCP** (5 herramientas, sin aprobar ni fusionar) | Delegar desde Claude Code u otro cliente; la decisión sigue siendo humana |
| Actividad en vivo del agente | Además **subagentes** (Task) y decisiones visibles en los enlaces | El programador puede repartir trabajo; la persona necesita ver esas rutas |

Se mantuvo: app de escritorio local, Claude Code como CLI oficial (la app nunca toca
credenciales), SQLite como historial append-only y la aprobación humana como única puerta
a la rama base.
