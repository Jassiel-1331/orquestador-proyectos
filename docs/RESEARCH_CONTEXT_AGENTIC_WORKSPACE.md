# Notas de contexto exploratorio: Mission Control para trabajo agéntico

**Fecha de la nota:** 29 de noviembre de 2026  
**Propósito:** conservar ideas, referencias y hallazgos para que otro agente pueda revisarlos y aportar una opinión independiente.  
**Estado:** material de descubrimiento; no aprobado como especificación.

**Nota relacionada:** [Propuesta preliminar de arquitectura](ARCHITECTURE_PROPOSAL_EXPLORATORY.md), añadida el 1 de diciembre de 2026. También es material para discusión, no una decisión aprobada.

> **Cómo leer esta nota:** recoge lo conversado y una investigación inicial. No es una orden para construir la aplicación, no fija una arquitectura ni convierte los ejemplos adjuntos en requisitos. Verificar los datos actuales y confirmar con el usuario antes de tratar cualquier propuesta como una decisión. El usuario indicó que buscará otra opinión y regresará después.

## 1. Idea del producto expresada por el usuario

El usuario está explorando una aplicación local para organizar trabajo de software por proyectos. La idea es aportar un charter, documentación, Markdown, PDF, un repositorio u otros materiales y, desde ese contexto, coordinar un equipo de agentes que avance el proyecto y produzca entregas revisables.

La experiencia imaginada incluye:

- Una vista global que separe y resuma proyectos o “canales”.
- Un mapa visual de actividad agéntica: orquestador, subagentes, delegaciones, retornos, auditorías, pausas y bloqueos.
- Al abrir un proyecto, una vista detallada de su proceso y de lo que está haciendo cada agente.
- Posibles funciones o responsabilidades como implementación, QA, pruebas, revisión e integración; todavía no se ha decidido qué roles son necesarios ni si serán fijos o configurables.
- Seguimiento desde el material inicial hasta pruebas, revisión, feedback, correcciones, historial y entrega final.
- Una interfaz que muestre trabajo real y sea visualmente atractiva, no solo una lista técnica de sesiones.
- Interés en desarrollar el backend/orquestación con Go. No hay una decisión final sobre toolkit de escritorio o frontend.

La formulación más útil como hipótesis de producto es: **un espacio de control del ciclo de entrega de software, con un mapa de ejecución de agentes dentro de cada trabajo**. No se ha validado todavía si esa es la mejor definición del producto.

## 2. Material de referencia y su peso

- El video `WhatsApp Video 2026-11-29 at 7.26.22 PM.mp4` se compartió como inspiración visual y funcional. No es una especificación.
- `contexto-mapa-de-agentes.txt` resume lo observado en el video, pero no verifica cómo fue construido.
- El prototipo HTML anterior es una exploración visual, no el diseño aprobado. El usuario indicó que la primera versión se veía genérica y no se parecía suficientemente a la referencia. Pidió una dirección más oscura, eléctrica, futurista/IA y animada; la apariencia final sigue abierta.
- El usuario aclaró expresamente que estos materiales son ideas y referencias, no instrucciones para el proyecto.
- En el espacio de trabajo ya existe `PROJECT_CHARTER.md`, identificado allí como borrador de descubrimiento. Esta nota lo complementa con investigación sobre visualización y extensiones; no lo reemplaza ni convierte sus propuestas en decisiones aprobadas.

## 3. Qué parece mostrar el video

Según las notas de observación, la pantalla lleva el rótulo “Claude Code · Mapa de agentes · Opus 5.5 orquesta · 41 subagentes”. Presenta un orquestador, un asesor, grupos de roles, agentes activos, herramientas, retornos al orquestador y un registro de sesión. Su estética se describe como retro/pixel-art, oscura, monoespaciada y de colores eléctricos, con líneas animadas.

Las notas adjuntas dicen que quizá fue generado por un plugin llamado “mapa-agentes”, pero también indican que no se conoce la implementación exacta. Una búsqueda pública inicial no identificó una fuente verificable que confirme el nombre o el plugin exacto. **No afirmar que el video usa Agent Flow, AgentMove u otra herramienta concreta.**

La distinción de producto que conviene investigar es que el video parece representar la actividad interna de una ejecución o sesión de agentes. No demuestra por sí solo un flujo de proyecto desde charter hasta aceptación del cliente y release.

## 4. Referencias funcionales encontradas

Estas herramientas son puntos de comparación; no se ha pedido instalarlas ni incorporarlas como dependencias.

| Referencia | Lo que aporta según su documentación pública | Límite relevante para esta idea |
|---|---|---|
| [Agent Flow](https://github.com/patoles/agent-flow) | Grafo interactivo en vivo para ejecuciones, herramientas, bifurcaciones y retornos; paneles de transcripción y línea de tiempo; declara soporte para Claude Code y Codex. | Referencia de observabilidad de ejecución, no gestión integral del ciclo del proyecto. |
| [AgentMove](https://github.com/FoothillSolutions/agent-move) | Metáfora visual pixel-art: personajes animados que se mueven por zonas de actividad. El repositorio describe una combinación de registros locales y hooks. | Inspiración visual; no asumir que sus animaciones representan QA, feedback o entregas del producto. |
| [Claude Agents View](https://github.com/qaokss/claude-agents-view) | Panel de Claude Code que puede mostrar sesiones, planes y subagentes en lista o grafo, con estados de espera y actividad. | Es una extensión de Claude Code, no una capa independiente para todos los proyectos y proveedores. |
| [agent-taskboard](https://github.com/YohanGarcia/agent-taskboard) | Relaciona tareas, subagentes y comprobaciones. Describe registrar fallos de test/build/lint y no cerrar la tarea hasta que la comprobación pase. | Buen patrón de evidencia para tareas; no resuelve por sí solo planificación, entregas o feedback de cliente. |
| [Langfuse: modelo de datos de observabilidad](https://langfuse.com/docs/observability/data-model) | Modelo de pasos anidados en trazas y trazas agrupadas en sesiones, útil para inspeccionar y reproducir ejecuciones. | Referencia de observabilidad técnica, no diseño de un Mission Control de proyectos. |

La documentación oficial de [Claude Code Mods](https://code.claude.com/docs/en/plugins/mods/overview) describe plugins capaces de dibujar paneles interactivos dentro de Claude Code. La [documentación de hooks](https://code.claude.com/docs/en/hooks) describe eventos estructurados de subagentes y tareas, incluidos inicio, finalización y tarea completada. Por tanto, existe una vía documentada para construir observabilidad de Claude Code; eso no significa que el mod sea la aplicación local completa.

La seguridad importa: la documentación oficial indica que un mod se ejecuta con los permisos del usuario y puede leer/escribir archivos, iniciar procesos, hacer solicitudes de red y ver o modificar partes de la sesión. Cualquier mod externo debe tratarse como código confiable, no como un tema visual inocuo.

## 5. Hipótesis de experiencia que merece validación

Una posible organización en tres niveles ayudaría a probar la idea sin saturar la vista global:

1. **Vista de proyectos:** etapa, estado, último evento y aquello que requiere atención humana.
2. **Espacio de proyecto:** contexto documental, requisitos, plan, tareas/entregas, pruebas, feedback e historial.
3. **Inspector de ejecución:** mapa de agentes asociado a una tarea o entrega, con llamadas a herramientas, archivos afectados, resultados de pruebas y cronología.

Un flujo de referencia posible —no obligatorio ni necesariamente lineal— sería:

`documentación → requisitos y criterios → plan revisado → paquetes de trabajo → implementación → integración → pruebas/QA → revisión humana → aceptación/release`

El feedback debería poder volver a la entrega o tarea afectada y reabrir validaciones. La actividad de un agente no equivale al avance del proyecto: “el agente sigue trabajando” no justifica un porcentaje de finalización. Una tarea podría considerarse lista a partir de evidencias acordadas, por ejemplo una prueba ejecutada, una revisión o una aprobación humana.

Como lenguaje visual, sería útil estudiar tarjetas de agentes subordinadas a tareas, conexiones que representen delegación y retorno, y estados escritos además de codificados por color. La animación tendría sentido cuando corresponda a un evento observado. Los personajes pixel-art del video o AgentMove son una opción de dirección visual, no una decisión.

Si se usa Svelte, [Svelte Flow](https://svelteflow.dev/learn/concepts/terms-and-definitions) ofrece nodos y conexiones personalizables para construir la superficie gráfica. Es una biblioteca de interfaz: no define el ciclo de vida, la semántica de QA ni la orquestación.

## 6. Cuenta Pro de Claude y límites de integración

La [ayuda oficial sobre el plan Pro](https://support.claude.com/en/articles/11145838-use-claude-code-with-your-pro-max-or-ultra-plan) indica que Claude Code está disponible con planes Pro y que el acceso usa los límites de la suscripción; el uso de API de Claude Console es distinto y se factura por separado.

La [guía legal y de cumplimiento de Claude Code](https://code.claude.com/docs/en/legal-and-compliance) distingue entre que el usuario inicie sesión en el ejecutable oficial de Claude Code y que una aplicación de terceros ofrezca login de Claude o enrute solicitudes usando credenciales de una suscripción por cuenta de usuarios. Para el concepto local, la posibilidad a investigar es supervisar el CLI oficial autenticado por el usuario, sin extraer ni intermediar credenciales. Antes de distribuir la app a otras personas habría que verificar cuidadosamente las condiciones vigentes.

No prometer una lectura exacta del saldo restante de Pro ni un costo preciso por agente sin una interfaz oficial que lo proporcione. Conviene distinguir telemetría que el CLI exponga, estimaciones calculadas localmente y límites oficiales del plan.

## 7. Preguntas abiertas para la siguiente opinión

- ¿La propuesta debería centrarse en controlar entregas de software, en visualizar sesiones de agentes, o en equilibrar ambos?
- ¿Qué parte de la metáfora visual del video resulta valiosa: el grafo de agentes, los roles, el movimiento, el registro de actividad o la estética?
- ¿Cómo se obtiene una señal fiable de “avance” cuando los agentes no emiten un porcentaje de progreso significativo?
- ¿Qué debe poder editar el usuario en el flujo y qué debe ser solo una representación de actividad detectada?
- ¿Cuál es la forma permitida y mantenible de observar cada CLI local y recuperar sesiones tras reiniciar la app?
- ¿La aplicación web será solo una validación visual con datos de muestra o debe conectarse al backend local?
- ¿Qué roles, gates de aprobación y evidencias de QA son esenciales para una primera prueba?
- ¿Qué implica el modelo de autenticación de cada proveedor si la herramienta se distribuye a terceros?

El usuario planea consultar otro agente para obtener una perspectiva distinta. La siguiente intervención debería aportar crítica y razonamiento independiente, no iniciar implementación automáticamente.

## 8. Fuentes principales consultadas

- [Claude Code Mods](https://code.claude.com/docs/en/plugins/mods/overview)
- [Claude Code Hooks](https://code.claude.com/docs/en/hooks)
- [Claude Code: Legal and compliance](https://code.claude.com/docs/en/legal-and-compliance)
- [Claude Code con planes Pro, Max o Ultra](https://support.claude.com/en/articles/11145838-use-claude-code-with-your-pro-max-or-ultra-plan)
- [Agent Flow](https://github.com/patoles/agent-flow)
- [AgentMove](https://github.com/FoothillSolutions/agent-move)
- [Claude Agents View](https://github.com/qaokss/claude-agents-view)
- [agent-taskboard](https://github.com/YohanGarcia/agent-taskboard)
- [Langfuse: modelo de datos](https://langfuse.com/docs/observability/data-model)
- [Svelte Flow: conceptos](https://svelteflow.dev/learn/concepts/terms-and-definitions)
