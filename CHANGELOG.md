# Changelog

Formato basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/). Versionado
semántico. Los enlaces apuntan a issues y PRs de
[Jassiel-1331/orquestador-proyectos](https://github.com/Jassiel-1331/orquestador-proyectos).

## [1.4.0] — 2026-12-14

### Añadido
- **Permitir internet al programador**, por proyecto (desactivado por defecto): puede buscar
  y leer páginas web (WebSearch, WebFetch) sin pedir aprobación. Solo lee la web; los
  comandos de red siguen sin permitirse (RN-09).

### Corregido
- **Bucle de correcciones cuando al agente le faltan permisos**: en segundo plano nadie puede
  aprobar lo que Claude Code pide (por ejemplo `curl` o WebFetch), y el revisor devolvía el
  trabajo una y otra vez. Ahora la app registra las acciones negadas, las muestra en el paso
  del programador y, si el trabajo vuelve, te lo pasa con una nota que dice qué le faltó.
  ([#35](https://github.com/Jassiel-1331/orquestador-proyectos/issues/35))

## [1.3.0] — 2026-12-14

### Cambiado
- **El proyecto se llama RepoHive** (antes Mission Control): ventana, interfaz, servidor MCP,
  autor de los commits del agente («RepoHive · agente programador») y documentación. Se
  mantienen la carpeta de datos (`%APPDATA%\MissionControl`), el ejecutable y el módulo Go para no
  perder proyectos ni configuraciones; las fusiones aprobadas con el nombre anterior se siguen
  encontrando.

## [1.2.1] — 2026-12-11

### Corregido
- **Animaciones entrecortadas durante una ejecución**: cada evento de los agentes recalculaba
  toda la vista. Ahora los eventos se agrupan y la vista se actualiza como mucho una vez por
  cuadro. Con 3000 eventos y 25 por segundo: de 27 a 60 fps y sin cuadros lentos.
- El texto del botón de la tarjeta de resultado ya no se sale del botón.
  ([#31](https://github.com/Jassiel-1331/orquestador-proyectos/pull/31))

## [1.2.0] — 2026-12-11

### Añadido
- **Skills según la tarea**: Mission Control encuentra las skills del repositorio, las
  personales y las del catálogo de plugins. El planificador elige como mucho 3 cuando la tarea,
  sus criterios o el documento de referencia las piden, con el motivo; el programador las sigue
  y el revisor sabe cuáles debía seguir. Las del catálogo se cargan solo para ese intento con un
  plugin temporal, sin instalar nada. Ajuste por proyecto (catálogo, solo instaladas o ninguna),
  lista de skills en Ajustes, skills en el plan y «Sigue la guía…» en la actividad (RN-08).

## [1.1.0] — 2026-12-11

### Cambiado
- **Subagentes visibles en el lienzo**: cada subagente es una tarjeta bajo la del agente que
  lo lanzó, unida por un árbol de flechas. Mientras trabaja muestra sus últimas acciones; al
  terminar, lo que le devolvió al agente principal. El traspaso al siguiente agente rodea a
  los subagentes en vez de cruzarlos. ([#27](https://github.com/Jassiel-1331/orquestador-proyectos/issues/27))

## [1.0.0] — 2026-12-08 (entrega final)

### Añadido
- **Servidor MCP** (`list_projects`, `list_tasks`, `create_task`, `start_task`, `task_status`)
  en `127.0.0.1:47821` y puente stdio `missioncontrol mcp`. Sin aprobar ni fusionar.
  ([#8](https://github.com/Jassiel-1331/orquestador-proyectos/issues/8), [#18](https://github.com/Jassiel-1331/orquestador-proyectos/pull/18))
- **Commits del agente identificables**: autor «Mission Control · agente programador» con
  trailers `Agent`, `Agent-Roles`, `Task`, `Run`, `Attempt`; fusión firmada por la persona con
  `Approved-by`. ([#9](https://github.com/Jassiel-1331/orquestador-proyectos/issues/9), [#17](https://github.com/Jassiel-1331/orquestador-proyectos/pull/17))
- **Specs** (`specs/`), diagrama de arquitectura final, AI Development Log, `CLAUDE.md` y
  skills del proyecto. ([#10](https://github.com/Jassiel-1331/orquestador-proyectos/issues/10)–[#13](https://github.com/Jassiel-1331/orquestador-proyectos/issues/13))
- README con la autoría y el reparto persona / agente; capturas de evidencia.
  ([#22](https://github.com/Jassiel-1331/orquestador-proyectos/pull/22), [#24](https://github.com/Jassiel-1331/orquestador-proyectos/pull/24))

### Eliminado
- Maqueta de referencia `docs/referencias/MVP_PREVIEW.html`, que no forma parte de la entrega.
  ([#25](https://github.com/Jassiel-1331/orquestador-proyectos/issues/25))

## [0.4.0] — 2026-12-07

### Añadido
- Registrar una carpeta sin git: la app hace `git init`, `.gitignore` y commit inicial.
- Crear un proyecto desde cero con una descripción; el equipo puede empezar la primera versión.
- Levantar el proyecto o un intento (detecta el stack, instala dependencias, detecta la URL).
- Lienzo en vivo: actividad por rol, subagentes, decisiones en los enlaces.
- Nodo de resultado: rama, commit y archivos fusionados; botón para abrir en el navegador.
- Panel lateral replegable con pin; cabecera compacta; carriles más altos.
- CI en GitHub Actions (Go + interfaz) y convención de commits humano/agente.
  ([#1](https://github.com/Jassiel-1331/orquestador-proyectos/issues/1)–[#7](https://github.com/Jassiel-1331/orquestador-proyectos/issues/7), [#15](https://github.com/Jassiel-1331/orquestador-proyectos/pull/15), [#16](https://github.com/Jassiel-1331/orquestador-proyectos/pull/16))

### Corregido
- Intentos aprobados mostraban "el worktree ya no existe": el diff se obtiene de la fusión.

## [0.3.0] — 2026-12-04

### Añadido
- Tareas propuestas a partir de un documento (PDF, Markdown, imagen).
- Vista de proyecto en dos columnas.

### Corregido
- La rama base podía guardarse como `HEAD`; ahora se usa la rama real y se reparan los
  proyectos existentes al arrancar.

## [0.2.0] — 2026-12-04

### Añadido
- Equipo de agentes: planificador, programador, pruebas, revisor y compuerta humana, con
  correcciones automáticas acotadas.
- Interfaz de carriles animados por rol.

### Cambiado
- Las tarjetas no usan bordes de color; la fase la indica la animación.

## [0.1.0] — 2026-12-01

### Añadido
- Base: Wails v3 + Svelte + Go, SQLite, adaptador de Claude Code (`stream-json`), worktree por
  tarea, diff y fusión con aprobación humana.
