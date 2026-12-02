# Mission Control — Orquestador local de proyectos con agentes de IA

## Problema

Un desarrollador que usa agentes de IA (como Claude Code) en varios proyectos trabaja con **sesiones aisladas**: al cerrar una o cambiar de proyecto pierde la visión de qué avanzó, qué falló y qué falta. Además, el agente modifica el repositorio directamente, y sus cambios son difíciles de revisar o revertir.

## Outcome

> El usuario **delega tareas de código** a agentes que trabajan **solos y en un espacio aislado**, **ve en una sola app** en qué etapa va cada tarea y qué falló, y **solo interviene al final** para revisar los cambios y aprobarlos o devolverlos.

**Resultados esperados:**

- **Vista global:** el estado real de todos los proyectos en una sola pantalla.
- **Trabajo seguro:** cada tarea corre en una copia aislada del repositorio; nada llega a la rama principal sin aprobación.
- **Avance con evidencia:** una tarea avanza solo si sus pruebas pasan, no porque el agente "siga trabajando".
- **Historial persistente:** al reabrir la app, el trabajo y su registro siguen ahí.
