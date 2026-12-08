# Guion de la presentación (4 minutos)

Presentación: [Mission Control — Presentación final](https://claude.ai/artifact/G5tVaFhvFdaCKxrYn9f3h4)
(5 láminas; notas del orador en cada una). Fecha: 14 de diciembre de 2026, 6:30 p. m.

| Tiempo | Lámina | Mensaje |
|---|---|---|
| 0:00–0:25 | 1 · Portada | Qué es y qué problema resuelve: un equipo de agentes que trabaja aislado; la persona decide |
| 0:25–0:55 | 2 · Arquitectura | Original (un agente) → final (cuatro roles, worktree por intento, vista previa, MCP) |
| 0:55–1:30 | 3 · Entregables | Specs, pruebas + CI, git humano/agente, modelo de datos + MCP |
| 1:30–2:00 | 4 · AI log | Qué hizo la IA, qué decidió la persona, qué corregimos |
| 2:00–4:00 | 5 · Demo | En vivo (abajo) |

## Proyecto de ejemplo ya preparado

**Pomodoro (demo)** en `C:\proyectos\pomodoro-demo` (sitio estático, pruebas con `node --test`),
construido por el equipo real de agentes:

| Tarea | Estado | Para qué sirve en la demo |
|---|---|---|
| Construir la primera versión | Aprobada y fusionada | Plan B: lienzo completo y resultado |
| Descanso largo y aviso sonoro | Aprobada y fusionada | Plan B y `git log` |
| Resumen del día | **En revisión** (delegada desde Claude Code por MCP) | Paso 3: probar y aprobar en vivo. **No la apruebes antes de la presentación** |

Si se aprueba por error, crea otra en revisión desde Claude Code (con la app abierta):
*"Con mission-control, crea en 'Pomodoro (demo)' una tarea con start=true: …"*. Tarda ~5 minutos.

## Antes de empezar (10 minutos antes)

- [ ] `bin\missioncontrol.exe` compilado desde `main` y abierto **una sola vez** (una segunda instancia no tiene servidor MCP); Claude Code con sesión iniciada (`claude --version`).
- [ ] "Resumen del día" sigue en revisión.
- [ ] Carpeta vacía para "Empezar desde cero" (p. ej. `C:\demo\tareas`).
- [ ] Terminal abierta en `C:\proyectos\pomodoro-demo` para `git log`.
- [ ] Claude Code con el MCP registrado: `claude mcp add --transport http mission-control http://127.0.0.1:47821/mcp`.
- [ ] Modo demo listo por si falla todo: `cd frontend; npm run dev` y abrir `http://localhost:9245/?demo`.
- [ ] Wi-Fi probado; notificaciones silenciadas; zoom del sistema al 100 %.

## Demo en vivo (2:00)

1. **0:00 · Proyecto desde cero.** Nuevo proyecto → "Empezar desde cero" → nombre `tareas`,
   descripción "Una app web de lista de tareas con Vite, sin backend" → marcar "Que el equipo
   empiece ya". Decir: *la app hizo `git init`, `.gitignore` y el commit inicial; no abrí
   ninguna terminal.*
2. **0:20 · Equipo en vivo.** En la tarea: carriles por rol, feed de acciones del programador,
   subagentes bajo su tarjeta, decisiones en los enlaces (si fallan pruebas, vuelve). No
   esperar a que termine: es una tarea de varios minutos.
3. **1:00 · Probar y aprobar** (en "Resumen del día", que está en revisión). "Probar esta versión" →
   se abre en el navegador. Volver y **Aprobar**: el nodo de resultado muestra rama, commit y
   archivos +/−; "Ver en el navegador".
4. **1:30 · Git.** En la terminal:
   ```powershell
   git log --format="%h %an | %s" -4
   ```
   en `C:\proyectos\pomodoro-demo`. Señalar el commit de **Mission Control · agente
   programador** y la fusión firmada por la persona. Opcional: `git log -1 --format=%B HEAD^2` para ver los trailers.
5. **1:45 · MCP.** En Claude Code: *"Usa mission-control para listar mis proyectos y dime el
   estado de la última tarea"* (o `create_task` con `start: true` y ver cómo aparece en la app).

## Plan B

- **Claude tarda o no hay red:** saltar el paso 1 y mostrar la tarea ya aprobada (lienzo
  completo, nodo de resultado, "Ver en el navegador") y el `git log`.
- **La app no abre:** modo demo (`http://localhost:9245/?demo`): flujo completo con agentes
  simulados, subagentes, aprobación y resultado.
- **Se acaba el tiempo:** cerrar con el paso 4 (git log): es la evidencia de "la IA construye,
  la persona decide".
