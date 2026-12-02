# Propuesta preliminar de arquitectura: Mission Control

**Fecha:** 1 de diciembre de 2026  
**Estado:** recomendación para discusión; no aprobada como arquitectura definitiva.  
**Propósito:** dar a agentes futuros un punto de partida técnico que puedan revisar, contrastar y mejorar.

> Esta propuesta resume una respuesta de arquitectura conversada con el usuario. No es una orden de implementación ni reemplaza `PROJECT_CHARTER.md`, que sigue siendo un borrador de descubrimiento. El usuario pidió guardar contexto para otros agentes; las elecciones aquí deben validarse antes de convertirse en decisiones.

Para la idea de producto y las referencias de visualización, consultar también [RESEARCH_CONTEXT_AGENTIC_WORKSPACE.md](RESEARCH_CONTEXT_AGENTIC_WORKSPACE.md).

## Resumen de la recomendación

Empezar con una aplicación **local-first y modular**, en un solo proceso de producto:

- **Escritorio:** Wails v3.
- **Interfaz:** Svelte + TypeScript + Vite.
- **Mapa interactivo:** Svelte Flow, solo como superficie de visualización.
- **Núcleo y orquestación del proyecto:** Go, independiente de Wails y de los proveedores.
- **Persistencia inicial:** SQLite para estado e historial; archivos locales para documentos, salidas y artefactos grandes.
- **Ejecuciones:** supervisor Go y adaptadores separados para cada CLI/harness.
- **Web de validación:** misma UI y servicios Go, con un transporte web HTTP/eventos además del puente de escritorio.

La recomendación es un **monolito modular con puertos y adaptadores**, no microservicios en el MVP. La escalabilidad vendría de mantener separados el flujo del producto, la interfaz, la persistencia y los ejecutores.

## Diagrama de contexto

```mermaid
flowchart TB
    UI["Svelte + TypeScript<br/>Proyectos · Flujo · Inspector de ejecución"]
    CLIENT["Cliente de interfaz<br/>Puente Wails o HTTP/eventos web"]
    CORE["Núcleo Go<br/>Proyectos · tareas · aprobaciones · feedback"]
    DB[("SQLite<br/>Estado e historial")]
    FILES["Documentos y artefactos locales"]
    SUP["Supervisor de ejecuciones<br/>procesos · cancelación · workspaces"]
    CLAUDE["Claude Code CLI"]
    CODEX["Codex app-server"]
    ADAPTER["Adaptadores de proveedor<br/>normalización de eventos"]

    UI --> CLIENT --> CORE
    CORE <--> DB
    CORE <--> FILES
    CORE --> SUP
    SUP --> ADAPTER
    ADAPTER --> CLAUDE
    CLAUDE -->|"hooks HTTP / salida"| ADAPTER
    ADAPTER <-->|"JSON-RPC por stdio"| CODEX
    ADAPTER -->|"eventos normalizados"| CORE
    CORE -->|"estado y eventos"| UI
```

## Interfaz

### Tecnología y límites

Svelte + TypeScript + Vite encaja con una interfaz de escritorio construida con tecnologías web y un backend Go. Para el MVP, se propone una SPA porque la app interior no necesita posicionamiento web ni renderizado del lado del servidor. Si el objetivo cambia a un producto web público con rutas indexables o SSR, se debería volver a evaluar SvelteKit.

Wails v3 ofrece un puente entre Go y JavaScript con llamadas y eventos. Su modo servidor permite servir la misma aplicación mediante HTTP y transmitir eventos mediante WebSocket, lo que puede ayudar a validar la UI en navegador sin duplicar la lógica de Go. La documentación actual presenta Wails v3.0 como estable para escritorio y especifica Go 1.26 o posterior; Windows utiliza WebView2. Revisar esos requisitos en el entorno real antes de iniciar la implementación.

Svelte Flow puede representar nodos de tareas, agentes y conexiones. La lógica del estado debe seguir en Go/SQLite; arrastrar un nodo o cambiar su apariencia no debe marcar una tarea como completada.

### Tres escalas de navegación

1. **Proyectos:** estado, etapa, último evento y decisiones que esperan al usuario.
2. **Proyecto:** documentos, requisitos, plan, tareas, dependencias, QA, feedback e historial.
3. **Ejecución:** mapa de agentes asociado a una tarea, con actividad, herramientas, cambios, pruebas y retornos.

El estado persistido proviene del backend. El estado efímero de UI —selección de nodo, zoom, paneles abiertos, filtros— vive en el frontend. El mapa es una vista de tareas y eventos, no una fuente independiente de verdad.

Un contrato de frontend como `MissionControlClient` puede esconder el transporte:

- `WailsClient` para la app de escritorio.
- `HttpClient` para la vista servida en el navegador.

Ambos deberían invocar los mismos casos de uso de Go. Si mantener dos transportes complica el primer corte, se puede empezar por uno y conservar esta frontera para añadir el otro sin reescribir el dominio.

## Núcleo Go

### Límite del producto y del harness

Separar dos responsabilidades:

- **Mission Control:** es dueña del proyecto, su flujo, tareas, dependencias, estados, autorizaciones, criterios de aceptación, feedback y entregas.
- **Harness/CLI:** es dueño del ciclo interno de un agente, el modelo, sus herramientas y sus subagentes.

Mission Control inicia o conecta ejecuciones y observa sus eventos. El MVP no necesita implementar un motor de modelos y herramientas propio.

### Módulos posibles

```text
internal/
  projects/       proyectos y fuentes documentales
  workflow/       etapas, tareas, dependencias y gates
  runs/           ejecuciones y su ciclo de vida
  approvals/      permisos y decisiones humanas
  reviews/        checks, entregas y feedback
  workspaces/     repositorios y worktrees
  providers/      contratos compartidos de ejecutores
    claude/       integración Claude Code
    codex/        integración Codex
  events/         eventos canónicos y suscripciones
  persistence/    repositorios SQLite y archivos
  transport/      fachada Wails y servidor HTTP
```

Mantener los paquetes pequeños y organizados por responsabilidades de producto; no crear una capa genérica para cada tabla antes de tener necesidades reales.

### Adaptadores de ejecución

El supervisor debería poder iniciar, continuar, interrumpir y observar una ejecución, manteniendo `cwd`, salida, estado del proceso y resultado. La interfaz de cada adaptador debe declarar sus capacidades: no se debe asumir que todos los proveedores soportan las mismas acciones.

- **Claude Code:** investigar primero el CLI oficial y los hooks HTTP documentados para observar sesión, herramientas y subagentes.
- **Codex:** el app-server documenta JSON-RPC sobre `stdio`, con eventos de ejecución y solicitudes de aprobación. Para el primer corte, ese transporte es preferible al WebSocket del app-server, que la documentación actual marca experimental/no soportado.
- **Otros CLIs:** añadir un adaptador sin cambiar el dominio del producto.

Una forma de evento normalizado podría incluir `event_id`, `schema_version`, `project_id`, `run_id`, `agent_id` opcional, `provider`, `type`, `occurred_at` y `payload`. Ejemplos de tipos: `RunStarted`, `AgentStarted`, `ToolStarted`, `ApprovalNeeded`, `FileChanged`, `CheckFinished` y `RunFinished`.

Registrar el evento de forma persistente antes de publicarlo a la interfaz. Así, la vista puede volver a conectarse o reconstruirse desde el historial.

Para iniciar comandos, usar ejecución de procesos con argumentos explícitos y directorio de trabajo seleccionado; no concatenar texto variable en comandos de shell. Mantener los hooks y la vista de validación ligados a loopback en el modo local y no guardar tokens de autenticación de los proveedores.

### Persistencia inicial

SQLite puede guardar proyectos, tareas, ejecuciones, estado actual, referencias a artefactos y eventos. La salida extensa y los archivos importados pueden quedarse en un almacén local de archivos con metadatos y referencias en SQLite. Mantener el historial de eventos append-only y actualizar las vistas de estado actuales en la misma transacción; no hace falta adoptar event sourcing completo.

WAL puede permitir lectores mientras se escribe, pero SQLite sigue permitiendo un solo escritor a la vez y su modo WAL está pensado para procesos de una misma máquina, no para compartir la base entre servidores mediante un sistema de archivos de red. Para el MVP local es razonable; para una futura instancia multiusuario, migrar persistencia a PostgreSQL en vez de compartir el archivo SQLite.

## Escalado sin sobrediseñar

| Etapa | Forma posible | Qué se añade cuando exista la necesidad |
|---|---|---|
| MVP personal | Wails, núcleo Go, SQLite, un adaptador y concurrencia limitada | Importación, planificación revisable, ejecución observable, evidencia de QA y feedback. |
| Más trabajo en paralelo | Workspaces aislados por tarea, supervisor persistente y límites de concurrencia | Git worktrees, recuperación tras cierre y una política clara de merge/revisión. |
| Ejecutor en segundo plano | Host de ejecución local separado de la ventana | Separarlo como proceso local si los agentes deben seguir trabajando al cerrar la UI. |
| Producto multiusuario | API Go desplegada, almacenamiento compartido y workers | PostgreSQL, autenticación/autorización por usuario/proyecto, cola y almacén de artefactos cuando la carga lo justifique. |

La frontera del supervisor conviene definirla desde el inicio, pero ejecutarlo en el mismo proceso al principio. Extraerlo como daemon es una decisión futura que depende de si los trabajos deben sobrevivir al cierre de la interfaz. No sumar Redis, NATS, Kubernetes, Temporal ni microservicios al MVP sin un requisito que los necesite.

## Riesgos y decisiones pendientes

- Confirmar versión de Go, versiones objetivo de Windows/macOS/Linux y requisitos de instalación.
- Decidir qué significa cerrar la ventana mientras hay una ejecución activa.
- Elegir el primer proveedor según el supuesto que se quiera validar: sesión real autenticada, calidad de eventos, control de permisos o simplicidad de integración.
- Definir si la vista web es solo local/de desarrollo o si se contempla un producto alojado.
- Acordar qué datos de prompts, herramientas y archivos se guardan y por cuánto tiempo.
- Diseñar permisos, aprobación de acciones y aislamiento de workspaces antes de permitir paralelismo con cambios de archivos.
- Para Claude, conservar el login en el ejecutable oficial autenticado por el usuario. La documentación de Anthropic prohíbe que una aplicación de terceros ofrezca login de Claude o enrute credenciales de suscripciones para usuarios; verificar condiciones vigentes antes de distribuir el producto.

## Fuentes técnicas consultadas

- [Wails: arquitectura técnica](https://wails.io/contributing/overview/)
- [Wails: preguntas frecuentes y estado de v3](https://v3.wails.io/faq/)
- [Wails: modo servidor y eventos](https://v3.wails.io/guides/server-build/)
- [Svelte Flow: conceptos, nodos y conexiones](https://svelteflow.dev/learn/concepts/terms-and-definitions)
- [Vite: builds de producción](https://vite.dev/guide/build.html)
- [Go `os/exec`](https://pkg.go.dev/os/exec)
- [Claude Code: hooks](https://code.claude.com/docs/en/hooks)
- [Codex app-server](https://developers.openai.com/codex/app-server/)
- [SQLite: Write-Ahead Logging](https://www.sqlite.org/wal.html)
- [Claude Code: legal y autenticación](https://code.claude.com/docs/en/legal-and-compliance)
