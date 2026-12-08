# Outcome

## Problema

Quien usa agentes de IA (como Claude Code) en varios proyectos trabaja con **sesiones
aisladas**: al cerrar una o cambiar de proyecto pierde la visión de qué avanzó, qué falló y qué
falta. Además, el agente modifica el repositorio directamente y sus cambios son difíciles de
revisar o revertir. Un solo agente que planifica, programa y se revisa a sí mismo tampoco da
garantías: nadie contrasta su trabajo.

## Outcome

> La persona **delega tareas de código** a un **equipo de agentes con roles**
> (planificador, programador, pruebas, revisor) que trabaja **solo y en una copia aislada**
> del repositorio; **ve en vivo** qué hace cada rol y qué decide; y **solo interviene al
> final** para probar la entrega, aprobarla (se fusiona con su firma) o devolverla con
> comentarios.

## Resultados esperados

| Resultado | Cómo se cumple | Cómo se mide |
|---|---|---|
| Vista global | Panel de proyectos con tareas por estado | Abrir la app muestra todos los proyectos sin entrar a ninguno |
| Trabajo seguro | Un worktree de git por intento; nada llega a la rama base sin aprobación humana | `git log` de la rama base solo tiene fusiones firmadas por la persona |
| Avance con evidencia | Las pruebas del proyecto las ejecuta Mission Control (no el agente); el revisor da un veredicto estructurado | Un intento con pruebas fallidas nunca llega a "revisión" sin pasar por el programador |
| Trazabilidad | Pasos, eventos y costes en SQLite; commits del agente con trailers | Cada commit del agente enlaza tarea, intento y roles |
| Cero preparación manual | La app inicializa git, crea `.gitignore` y el commit inicial, o crea el proyecto desde un prompt | Un proyecto nuevo se puede crear y poner en marcha sin abrir una terminal |
| Ver el resultado | Botón para levantar el proyecto (o un intento) y abrirlo en el navegador | Tras aprobar, "Ver en el navegador" abre la app en `localhost` |
| Delegar desde otras herramientas | Servidor MCP local | Claude Code crea y sigue una tarea con `create_task` y `task_status` |

## Fuera de alcance

- Aprobar o fusionar de forma automática (siempre decide una persona).
- Ejecutar agentes en la nube o en otra máquina; todo corre en el equipo de la persona.
- Proveedores de agentes distintos de Claude Code.
- Publicar en GitHub desde la app (la persona hace push cuando quiere).
