# AI Development Log

Registro de cómo se usó IA generativa para construir RepoHive: qué herramienta, para
qué, qué decidió la persona y qué hubo que corregir. Complementa el historial de git, donde los
commits hechos con IA llevan los trailers `Agent: Claude Code` y `Co-Authored-By: Claude …`
(ver [CONTRIBUTING.md](../CONTRIBUTING.md)).

## Herramientas

| Herramienta | Uso |
|---|---|
| **Claude Code** (modelo Claude Opus, en la app de escritorio de Claude) | Pareja de programación: investigación, propuesta de arquitectura, implementación en Go y Svelte, pruebas, documentación, issues y PRs |
| **Claude Code CLI** en modo headless | Es el *motor* del producto: cada rol del equipo es un proceso `claude -p` |
| **Claude (haiku)** | Pruebas end-to-end con agentes reales (`MC_E2E=1`, ~US$0.02 por corrida) |
| **MCP** | RepoHive expone un servidor MCP; se verificó con Claude Code por HTTP y por stdio |
| **Navegador integrado / Edge headless** | Verificar la interfaz en modo demo y renderizar el diagrama de arquitectura |
| **GitHub CLI** | Issues, ramas, PRs y fusiones desde la sesión del agente |

## Forma de trabajo

1. La persona describe la necesidad en lenguaje natural (a veces con capturas o un mockup).
2. El agente explora el código, propone el enfoque y lo implementa en una rama.
3. El agente verifica: `go vet`, `go test`, `svelte-check`, build de producción y prueba de la
   interfaz en el navegador (modo demo) o con la app real.
4. La persona revisa el resultado en la app y da retroalimentación; se itera.
5. Desde la alineación con la rúbrica: issue → rama → PR con CI → fusión cuando CI está verde.

Regla fija: la persona decide alcance, diseño visual y prioridades; el agente no toma
decisiones irreversibles fuera de lo pedido (p. ej. nunca desactivó protecciones del sistema).

## Bitácora

| Fecha | Necesidad (palabras de la persona, resumidas) | Qué hizo la IA | Qué decidió la persona | Correcciones |
|---|---|---|---|---|
| 25 nov | Una vista común del trabajo de varios agentes en varios proyectos | Investigación de contexto, charter y propuesta de arquitectura (`docs/`) | Local-first, app de escritorio, usar el CLI oficial con la sesión del usuario (sin manejar credenciales) | — |
| 1 dic | Base del prototipo | Esqueleto Wails v3 + Svelte + Go, SQLite, adaptador de Claude Code con parseo de `stream-json`, worktree por tarea | Stack (Wails/Svelte/Go) | — |
| 4 dic | "Un equipo de agentes", interfaz de carriles según su mockup | Runner con roles (planificador, programador, pruebas, revisor, persona), reintentos, lienzo con carriles animados | El diseño de carriles; **sin bordes de color en tarjetas** (la fase la indica la animación) | Se quitaron las franjas de color tras su revisión |
| 4 dic | Tareas a partir de documentos; error al fusionar | Borradores de tareas desde PDF/MD/imagen; detección de la rama base real | — | Proyectos registrados con `HEAD` como rama base: se corrigió y se repararon los existentes al arrancar |
| 7 dic | "Que la app valide y cree los repos… y que pueda levantar el proyecto" | `projectx` (detectar stack, preparar repo, crear desde cero) y `preview` (levantar, URL, salida) | Flujo de "Empezar desde cero" con el equipo arrancando solo | Instalación en subcarpetas usaba `cd` → `npm install --prefix`; `node_modules` podía entrar al diff → exclusión local |
| 7 dic | Cabecera compacta, panel lateral replegable con pin, carriles más altos, ver decisiones y subagentes en vivo | Rediseño de `TaskView`, `FlowCanvas`, `StepCard`; feed en vivo, subagentes, decisiones en los enlaces | Comportamiento del panel (pin, X, reabrir) "estilo Claude" | Etiquetas de retorno con símbolo duplicado |
| 7 dic | "Solo dice finalizado… no sabes qué pasó" | Nodo de resultado: rama, commit, archivos +/−, botón para abrir en el navegador | Que el botón aparezca al final, cuando está aprobado | Intentos aprobados mostraban "el worktree ya no existe" → diff desde la fusión (`merge^2`) |
| 7 dic | Alinear con la rúbrica sin desviarse | Plan de entregables; issues #1–#14, CI en GitHub Actions, PRs, convención humano/agente | Prioridad: rúbrica antes que funcionalidades nuevas; fecha objetivo 14 dic | — |
| 7 dic | "Haz el flujo completo que falta" | Fusiones con CI verde; commits del agente identificables (#9); servidor MCP (#8); specs, CHANGELOG, diagrama final, CLAUDE.md y skills | Autorizó al agente a fusionar los PRs con CI verde | — |
| 8 dic | Cerrar la entrega ajustada a lo que pide la guía, sin extras | Autoría en el README, capturas de evidencia, CHANGELOG 1.0.0; quitó una maqueta de referencia que no era parte de la entrega | Su nombre en el README y en la portada; el trabajo del agente sigue marcado como del agente | Puerto del modo demo en el guion (5173 → 9245) |
| 11 dic | "Los subagentes solo salen como un recuadro… no ves qué hacen ni qué le devuelven al padre" | Subagentes como nodos en el lienzo con sus acciones en vivo y lo que devuelven (v1.1.0, #27) | Cómo debía verse la interacción entre agente y subagentes | Enlaces y etiquetas que cruzaban las tarjetas de los subagentes |
| 11 dic | "Que el sistema pueda buscar y utilizar skills si el diseño del usuario lo permite o lo requiere" | Descubrimiento de skills (repositorio, personales y catálogo de plugins), elección por el planificador, carga temporal con `--plugin-dir`, ajuste por proyecto e interfaz (RN-08) | Que el equipo use skills cuando la tarea lo pida | Un reemplazo de texto rompió una línea del modo demo; se detectó con `svelte-check` |
| 11 dic | "Las animaciones se ven entrecortadas"; "a veces el texto se sale del botón" | Medición de fluidez con carga real simulada; eventos agrupados por cuadro (27 → 60 fps); botón con recorte | Reportó ambos problemas desde la app | El panel del navegador oculto falseaba las primeras mediciones |
| 14 dic | "Mejor que sea RepoHive" | Cambio de nombre en la app, el servidor MCP, la documentación y las láminas, conservando la carpeta de datos | El nombre del proyecto | Las fusiones aprobadas con el nombre anterior se dejaban de encontrar: se buscan también por el asunto antiguo |

## Incidentes y cómo se resolvieron

- **Windows Smart App Control bloqueaba los binarios de prueba y de la app.** El agente lo
  diagnosticó (registro y visor de eventos) pero **no lo desactivó**: lo hizo la persona.
- **Prueba de la vista previa con códigos ANSI** escrita con bytes literales; se reescribió con
  escapes `\x1b` para que fuera estable.
- **Bindings regenerados** devolvían `T[] | null`; se ajustó la interfaz con `?? []`.
- **El agente nunca ve credenciales**: la autenticación queda en el CLI de Claude Code
  (RN-50). El correo de la persona no se incluye en peticiones externas.

## Qué aportó la IA y qué no

- **Aceleró:** exploración de APIs (Wails v3, MCP, stream-json de Claude Code), código
  repetitivo, pruebas, documentación y verificación visual.
- **No sustituyó:** las decisiones de producto (qué construir, cómo se ve, qué se aprueba),
  la validación en la máquina real ni la aprobación de cada cambio.
- **Riesgos que se controlaron:** cambios grandes difíciles de revisar → ramas y PRs con CI;
  agentes que se autoevalúan → roles separados y pruebas ejecutadas por la app; autoría
  confusa → trailers y autor del agente.

## Métricas (8 dic)

- ~5.100 líneas de Go y ~4.200 de Svelte/TypeScript.
- 20 pruebas Go (2 end-to-end con Claude real); CI en cada PR.
- Issues #1–#14, #21, #23 y #25; PRs #15–#24 y #26.
