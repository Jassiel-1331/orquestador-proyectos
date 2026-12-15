# Reglas de negocio

Cada regla lleva un identificador (`RN-xx`) para enlazarla desde criterios de aceptación,
pruebas y PRs.

## Equipo de agentes

- **RN-01 · Roles.** Un intento pasa por: planificador (opcional por proyecto) → programador →
  pruebas (si el proyecto tiene comando de pruebas) → revisor (opcional) → persona.
- **RN-02 · Permisos por rol.** El planificador y el revisor son de **solo lectura**: se les
  quitan `Edit`, `Write`, `MultiEdit`, `NotebookEdit`, `Bash` y `PowerShell`. Solo el
  programador edita, y solo dentro del worktree del intento (`--permission-mode acceptEdits`).
- **RN-03 · Las pruebas no las ejecuta el agente.** El comando de pruebas lo lanza Mission
  Control en el worktree; su código de salida decide si el intento avanza.
- **RN-04 · Correcciones automáticas acotadas.** Si fallan las pruebas o el revisor pide
  cambios, el trabajo vuelve al programador con la evidencia (salida o hallazgos), como mucho
  `MaxFixes` veces (por defecto 2, rango 0–5). Si se agotan: pruebas fallidas → el intento
  falla; revisor insatisfecho → llega a la persona con un aviso.
- **RN-05 · Salida estructurada.** Planificador y revisor responden con un esquema JSON
  (`--json-schema`); el veredicto del revisor es `aprobado` o `cambios`.
- **RN-06 · Límites.** Máximo 2 intentos simultáneos y 40 turnos por agente.
- **RN-07 · Subagentes.** El programador puede delegar en subagentes (herramienta Task); en
  repos grandes el planificador puede explorar en paralelo. La interfaz muestra cada subagente
  bajo su tarjeta como un nodo propio: sus últimas acciones mientras trabaja y, al terminar,
  lo que le devolvió al agente principal, con la flecha de vuelta.
- **RN-08 · Skills.** El equipo puede usar las skills de Claude Code: las del repositorio
  (`.claude/skills`), las personales (`~/.claude/skills`) y, si el proyecto lo permite, las
  del catálogo de plugins descargado (`~/.claude/plugins/marketplaces`). El planificador elige
  como mucho 3, solo si la tarea, sus criterios o el documento de referencia las piden, y dice
  para qué. RepoHive descarta los nombres que no existen. Las del catálogo se copian a
  un plugin temporal (`mc-catalogo`) que se carga con `--plugin-dir` solo en ese intento: no se
  instala nada, no se toca el repositorio y no se traen hooks ni servidores del plugin. El
  programador las carga con la herramienta Skill antes de programar y el revisor sabe cuáles
  debía seguir. Ajuste por proyecto: `catalogo` (por defecto), `instaladas` o `no`
  (`--disable-slash-commands`).
- **RN-09 · Permisos en segundo plano.** Los agentes corren sin ventana: lo que Claude Code
  pediría aprobar (comandos de red como `curl`, ejecutar scripts, WebFetch, WebSearch) se les
  niega. Por proyecto se puede **permitir internet al programador** (`--allowedTools WebFetch
  WebSearch`, desactivado por defecto); solo lee la web y no ejecuta comandos. RepoHive
  registra cada acción negada (`agent.denied`) y, si las pruebas o el revisor devuelven un
  trabajo al que le faltaron permisos, **no sigue corrigiendo**: lo pasa a la persona con una
  nota que dice qué le faltó y cómo resolverlo, porque otra vuelta no lo cambiaría.

## Compuerta humana

- **RN-10 · Solo una persona aprueba.** Ningún componente (ni el revisor, ni el servidor MCP)
  puede aprobar ni fusionar. El intento queda en `revision` hasta que la persona decide.
- **RN-11 · Decisiones posibles.** Aprobar (se fusiona), devolver con comentarios (el equipo
  continúa en el mismo worktree y sesión) o descartar (se borra el worktree y la rama).
- **RN-12 · Los comentarios se acumulan.** Cada devolución añade sus indicaciones a las
  anteriores, para que el revisor no trate como fuera de alcance lo que se pidió después.
- **RN-13 · Probar antes de decidir.** Durante la revisión se puede levantar el intento
  (su worktree) y abrirlo en el navegador.

## Git

- **RN-20 · Aislamiento.** Cada intento trabaja en un worktree propio (rama `mc/<id>`) creado
  desde el commit actual de la rama base. La rama base no se toca hasta aprobar.
- **RN-21 · Rama base válida.** La rama base debe ser una rama local con commits (nunca `HEAD`
  desacoplado). Al fusionar, el repositorio debe estar en esa rama y sin cambios sin confirmar.
- **RN-22 · Autoría identificable.** El commit con el trabajo del equipo tiene como autor
  `RepoHive · agente programador` y trailers `Agent`, `Agent-Roles`, `Task`, `Run`,
  `Attempt`. La fusión (`--no-ff`) la firma la identidad de git de quien aprueba, con
  `Approved-by`. El asunto de la fusión es `RepoHive: <título>`.
- **RN-23 · Conflictos.** Si la fusión choca, se aborta y la rama base queda intacta.
- **RN-24 · Nada ajeno en el diff.** `node_modules/` instalado para una vista previa se excluye
  localmente (`.git/info/exclude`), nunca se confirma.

## Proyectos

- **RN-30 · Preparación automática.** Al registrar una carpeta sin git o sin commits, la app
  hace `git init -b main`, escribe un `.gitignore` básico si falta (excluye `.env`, claves,
  dependencias) y crea el commit inicial.
- **RN-31 · Proyecto desde cero.** Crear un proyecto nuevo exige una carpeta inexistente o
  vacía; se crea con README y commit inicial, y opcionalmente una primera tarea que el equipo
  empieza de inmediato.
- **RN-32 · Levantar.** El comando para levantar se toma de los ajustes del proyecto o se
  detecta del stack; si faltan dependencias se instalan antes. Solo se abren URLs `http(s)`.

## Persistencia y recuperación

- **RN-40 · Historial append-only.** Los eventos nunca se modifican ni se borran (salvo al
  borrar el proyecto o la tarea).
- **RN-41 · Cierre de la app.** Al cerrar, se detienen agentes y vistas previas; los intentos
  en curso quedan `interrumpida` y su tarea `fallida`, para reintentarla al volver.

## Seguridad

- **RN-50 · Credenciales.** La app nunca lee ni guarda credenciales: la sesión es la del CLI
  oficial de Claude Code.
- **RN-51 · MCP local.** El servidor MCP escucha solo en loopback y rechaza peticiones con
  `Origin` web ajeno (protección contra DNS rebinding).
