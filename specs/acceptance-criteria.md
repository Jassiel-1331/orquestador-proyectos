# Criterios de aceptación

Formato: *Dado / Cuando / Entonces*. La columna **Verificación** indica la prueba automatizada
(`go test ./internal/...`, corre en CI en cada PR) o la verificación manual en la demo.

## CA-1 · Equipo de agentes (RN-01…RN-09)

| # | Criterio | Verificación |
|---|---|---|
| 1.1 | Dado un proyecto con planificador, pruebas y revisor, cuando inicio una tarea, entonces se crea un worktree `mc/<id>` y el lienzo muestra los pasos plan → programación → pruebas → revisión → persona | `TestEndToEnd` (Claude real, `MC_E2E=1`) · demo |
| 1.2 | Dado que las pruebas fallan, cuando quedan correcciones disponibles, entonces el trabajo vuelve al programador con la salida y se ve el enlace "fallan pruebas" | `TestEndToEnd` · demo |
| 1.3 | Dado un rol de solo lectura, entonces su comando de Claude Code no permite editar ni ejecutar shell | `TestArgsPermissionsByRole` |
| 1.4 | Dado el stream de Claude Code, entonces se traducen mensajes, herramientas, subagentes y límites a eventos | `TestParse` |
| 1.5 | Dado que un agente lanza subagentes, entonces cada uno aparece bajo su tarjeta con sus acciones en vivo y, al terminar, con lo que le devolvió | `TestStreamSubagentResult`, demo |
| 1.6 | Dado una tarea que pide una convención o un diseño cubierto por una skill, entonces el planificador la elige con su motivo, el programador la sigue y el plan la muestra; los nombres inventados se descartan y con el ajuste «no» no hay skills | `TestSkillsEndToEnd`, `TestCatalogPluginEndToEnd` (Claude real), `TestResolveSkills`, `TestSkillsFor`, `TestSkillsArgsAndStream`, `TestDiscover`, `TestPrepare`, demo |
| 1.7 | Dado un proyecto que permite internet, entonces el programador recibe WebFetch y WebSearch; dado que Claude Code le niega acciones, entonces la app las registra y, si el trabajo vuelve por pruebas o revisor, pasa a la persona con una nota en vez de seguir corrigiendo | `TestAllowedToolsAndDenials`, `TestDeniedNote` |

## CA-2 · Compuerta humana (RN-10…RN-13)

| # | Criterio | Verificación |
|---|---|---|
| 2.1 | Dado un intento terminado, entonces queda en `revision` y solo la persona puede aprobar, devolver o descartar | `TestEndToEnd` |
| 2.2 | Cuando devuelvo con comentarios, entonces el equipo continúa en el mismo worktree y el revisor recibe todos los comentarios acumulados | `TestEndToEnd` |
| 2.3 | Dado un intento en revisión, cuando pulso "Probar esta versión", entonces se levanta su worktree y se abre en el navegador | `TestCommandDetectsURLAndStops`, `TestStaticServer` · demo |
| 2.4 | Ninguna herramienta MCP aprueba ni fusiona | `TestInitializeAndList`, `TestProtocolErrors` |

## CA-3 · Git (RN-20…RN-24)

| # | Criterio | Verificación |
|---|---|---|
| 3.1 | La rama base debe ser una rama real; `HEAD` desacoplado se rechaza | `TestBranchDetection` |
| 3.2 | Al aprobar, el commit del trabajo tiene autor "RepoHive · agente programador" y trailers `Agent`, `Task`, `Attempt`; la fusión la firma la persona | `TestMergeResult`, `TestAgentCommitMessage`, `TestMergeMessage` |
| 3.3 | Tras aprobar, el inspector muestra rama, commit y archivos cambiados (+/−), y el diff sigue disponible aunque el worktree ya no exista | `TestMergeResult` (`DiffRange base..merge^2`) · demo |
| 3.4 | `node_modules/` instalado para una vista previa no aparece en el diff | `TestBranchDetection` (`ExcludeLocally`) |

## CA-4 · Proyectos (RN-30…RN-32)

| # | Criterio | Verificación |
|---|---|---|
| 4.1 | Dada una carpeta sin git, cuando la registro, entonces se inicializa con `.gitignore` y commit inicial, sin confirmar `.env` | `TestPrepareFolderWithoutGit` |
| 4.2 | Cuando creo un proyecto desde cero con descripción, entonces se crea la carpeta con README y commit inicial, y (si lo marco) el equipo empieza la primera versión | `TestScaffold` · demo |
| 4.3 | Dado un proyecto Node en una subcarpeta, entonces se detectan los comandos de pruebas, levantar e instalación | `TestDetectNodeInSubfolder` |
| 4.4 | Dado un sitio estático o una carpeta vacía, entonces se detecta correctamente | `TestDetectStaticAndEmpty` |
| 4.5 | Sin comando para levantar, la vista previa falla con un mensaje claro | `TestNoCommand` |

## CA-5 · MCP (RN-51)

| # | Criterio | Verificación |
|---|---|---|
| 5.1 | `initialize` negocia la versión del protocolo y anuncia la capacidad `tools` | `TestInitializeAndList` |
| 5.2 | `create_task` con `start=true` crea la tarea y arranca el equipo; `task_status` informa rol en curso y si espera a una persona | `TestToolsFlow` · manual con Claude Code |
| 5.3 | Peticiones con `Origin` web ajeno → 403; el servidor no escucha fuera de loopback | `TestHTTPAndBridge`, `TestListenOnlyLoopback` |
| 5.4 | `missioncontrol mcp` reenvía por stdio; con la app cerrada responde un error que lo explica | `TestHTTPAndBridge` · manual con Claude Code |

## CA-6 · Persistencia (RN-40, RN-41)

| # | Criterio | Verificación |
|---|---|---|
| 6.1 | Al reabrir la app, proyectos, tareas, intentos y eventos siguen ahí | demo |
| 6.2 | Si cierro la app con un intento en curso, al volver aparece `interrumpida` y la tarea se puede reintentar | manual |

## CA-7 · Documentos

| # | Criterio | Verificación |
|---|---|---|
| 7.1 | Dado un PDF/Markdown de requisitos, cuando pido tareas, entonces se proponen tareas con objetivo y criterios | `TestDraftFromDocument` (Claude real, `MC_E2E=1`) |
