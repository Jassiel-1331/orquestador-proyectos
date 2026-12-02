# Charter del producto: Mission Control de proyectos agénticos

**Versión:** 0.1  
**Estado:** Borrador de descubrimiento  
**Fecha:** 25 de noviembre de 2026  
**Tipo de producto inicial:** herramienta personal, local-first  
**Nombre:** provisional y neutral respecto a proveedores de modelos

> Este charter recoge la conversación actual y convierte las decisiones más claras en una base de trabajo. No convierte los archivos de referencia en requisitos aprobados.

## 1. Resumen

Mission Control es una aplicación de escritorio para crear y coordinar proyectos mediante flujos de trabajo agénticos. El usuario aporta un charter, repositorio y documentos de referencia; la aplicación organiza esa información, propone tareas y permite ejecutar agentes locales desde una interfaz por proyectos.

El producto funciona como **capa de orquestación y observabilidad**: mantiene el estado del proyecto, inicia o supervisa procesos de agentes, muestra su actividad y registra revisiones, validaciones y entregas. Para el primer prototipo se prioriza probar los CLI oficiales autenticados por el usuario, en lugar de construir desde el principio una integración propia con cada API de modelos.

## 2. Visión

Dar al usuario una vista clara y persistente de un equipo de agentes por proyecto: qué trabajo existe, quién o qué proceso lo está ejecutando, qué archivos y pruebas están implicados, dónde hace falta una decisión humana y qué entrega quedó terminada.

La app debe ser independiente del proveedor. Claude Code o Codex pueden ejecutar tareas, pero no definen la identidad ni el modelo de datos de Mission Control.

## 3. Usuario y problema inicial

### Usuario inicial

Una persona que trabaja en varios proyectos locales, quiere darles contexto documental a agentes de programación y necesita coordinar su trabajo desde un panel persistente.

### Problema

Los agentes trabajan en sesiones separadas. Al cambiar de proyecto o cerrar una sesión se pierde una vista común de prioridades, dependencias, aprobaciones, pruebas y entregas. Un chat aislado no basta para inspeccionar un flujo de trabajo que puede durar varias sesiones o incluir varios agentes.

## 4. Objetivos del producto

1. Mostrar los proyectos en un Mission Control global, con su etapa, estado, tarea activa, bloqueo o aprobación pendiente y último evento.
2. Abrir cada proyecto en un espacio de trabajo que reúna documentos, charter, backlog, tareas, ejecuciones, pruebas, cambios y entregas.
3. Iniciar o supervisar ejecuciones agénticas locales mediante interfaces oficiales disponibles, conservando la autenticación gestionada por el propio CLI.
4. Convertir la salida de los procesos en eventos persistentes que permitan reconstruir qué ocurrió y reanudar el trabajo.
5. Permitir pausar, cancelar, revisar y aprobar acciones con impacto en archivos o en el alcance del proyecto.
6. Registrar por ejecución el uso que exponga el CLI. Las cifras estimadas deben presentarse como estimaciones, no como saldo oficial del plan.
7. Mantener una base técnica que permita validar la interfaz en una aplicación web, sin decidir todavía si habrá sincronización o un servicio web multiusuario.

## 5. Fuera del MVP

- Reemplazar un IDE o terminal completo.
- Ejecutar cambios o despliegues en producción sin aprobación humana.
- Crear un sistema propio de facturación o revender el uso de planes de Claude o ChatGPT.
- Leer, copiar, guardar o intermediar credenciales de sesión de los proveedores.
- Ofrecer inicialmente un servicio en la nube con cuentas y colaboración multiusuario.
- Permitir que el usuario diseñe cualquier grafo desde cero; el MVP usará flujos y dependencias acotados.
- Afirmar que Mission Control conoce el saldo global exacto de una suscripción, a menos que el proveedor ofrezca una interfaz oficial para consultarlo.

## 6. Lenguaje y modelo del producto

- **Proyecto / canal:** unidad principal de trabajo que aparece en el panel global.
- **Artefacto:** documento de origen, charter, historia, cambio aprobado, resultado de prueba o entrega.
- **Tarea:** unidad de trabajo con objetivo, criterios de aceptación, dependencias y permisos.
- **Ejecución:** proceso de agente iniciado para resolver una tarea. Puede usar un CLI, un SDK o una API según el adaptador disponible.
- **Evento:** hecho observado, como inicio, uso de herramienta, archivo modificado, espera de aprobación, prueba fallida o finalización.
- **Flujo:** secuencia o grafo de tareas y dependencias. El grafo representa lo que ocurre; no inventa actividad para llenar la interfaz.

Estados iniciales sugeridos para tareas y ejecuciones: `pendiente`, `lista`, `ejecutando`, `esperando_aprobación`, `bloqueada`, `fallida`, `completada` y `cancelada`.

## 7. Flujo principal del MVP

1. Crear un proyecto y seleccionar su carpeta o repositorio local.
2. Importar documentos de referencia, comenzando por Markdown y PDF.
3. Generar un borrador de charter y backlog con referencias a los documentos de origen.
4. Revisar y aprobar el alcance antes de generar tareas ejecutables.
5. Construir un flujo inicial de planificación, ejecución, QA e integración, con dependencias visibles.
6. Iniciar una ejecución local del CLI seleccionado desde el repositorio o un espacio de trabajo aislado.
7. Recibir eventos del proceso y actualizar el panel global y el espacio de proyecto.
8. Mostrar cambios, pruebas, errores y solicitudes de aprobación para revisión humana.
9. Registrar feedback como una propuesta de cambio; tras su aprobación, actualizar las tareas afectadas y volver a ejecutar las validaciones necesarias.
10. Conservar la entrega y el historial del flujo en el proyecto.

## 8. Experiencia de interfaz

### Mission Control global

Una fila compacta por proyecto. Debe priorizar etapa, estado, tarea activa, agentes en ejecución, aprobación pendiente, progreso observado y último evento. La topología completa no debe competir con la lectura global.

### Espacio de trabajo del proyecto

Vista detallada con secciones para:

- documentos de origen y charter;
- backlog, historias y feedback;
- grafo de tareas y dependencias;
- ejecuciones y actividad por agente;
- aprobaciones, pruebas e integración;
- entregas e historial de eventos.

El prototipo HTML adjunto inspira esta navegación de dos niveles. Sus datos de ejemplo y el botón de avance simulado no son requisitos funcionales.

## 9. Principios de control y trazabilidad

- Mostrar solo actividad recibida de un proceso o persistida por el orquestador.
- Guardar el estado y los eventos antes de depender de una vista en memoria.
- Vincular cada ejecución con proyecto, tarea, CLI, sesión, carpeta de trabajo y resultado.
- Mantener el inicio de sesión dentro del CLI oficial; Mission Control no debe extraer ni registrar tokens del proveedor.
- Pedir confirmación antes de conceder permisos amplios, cambiar el alcance aprobado o aceptar una entrega.
- Separar la cuota de suscripción, los créditos adicionales y la facturación de API cuando esa información esté disponible.
- Mostrar claramente las cifras que sean estimaciones locales del CLI.

## 10. Dirección técnica provisional

| Parte | Recomendación inicial | Estado |
|---|---|---|
| Backend y orquestación | Go, con servicios separados de la interfaz | Provisional |
| Escritorio | Wails v3 | Provisional; verificar requisitos de instalación por plataforma |
| Frontend | Svelte + TypeScript | Provisional |
| Visualización del flujo | Svelte Flow o equivalente | Provisional |
| Persistencia local | SQLite, con eventos y estados recuperables | Provisional |
| Adaptadores de ejecución | Interfaz por CLI/harness; empezar con un solo ejecutor | Pendiente de elección |
| Validación web | Frontend compartido; transporte HTTP local o adaptador de desarrollo | Pendiente de alcance |

La web de validación no implica automáticamente una versión alojada en la nube. Hay que definir si será una previsualización con datos de prueba o si hablará con los mismos servicios locales de Go.

## 11. Límites actuales de las integraciones

La documentación consultada al 25 de noviembre de 2026 confirma que Claude Code puede ejecutarse desde el CLI de forma no interactiva y emitir eventos JSON en streaming. Puede incluir uso y costos estimados por ejecución, pero esa estimación puede diferir de la facturación real. El uso de Claude y Claude Code comparte los límites de la suscripción. Si Claude Code se incluye o ejecuta desde un producto distribuido, se deben revisar y cumplir las condiciones comerciales de Anthropic.

OpenAI documenta el uso de Codex app-server y una vía de Sign in with ChatGPT para apps locales/open source; la disponibilidad para productos comerciales o alojados tiene condiciones adicionales. Cada adaptador debe respetar el método de autenticación permitido por su proveedor. El MVP no debe depender de leer archivos internos de credenciales ni de endpoints privados.

## 12. Criterios de aceptación del primer corte

- Se puede crear y reabrir un proyecto local.
- El usuario puede importar Markdown y PDF, y revisar el charter propuesto antes de ejecutarlo.
- El panel global refleja estados respaldados por eventos, sin progreso aleatorio.
- Una ejecución local del CLI elegido puede iniciarse, observarse, detenerse y quedar asociada a su tarea.
- La vista de proyecto permite inspeccionar eventos, salida, archivos modificados y resultado de validaciones.
- Un feedback genera una propuesta rastreable de cambio antes de alterar el flujo aprobado.
- El uso por ejecución aparece como estimado cuando el proveedor así lo indique; no se muestra como saldo oficial de cuenta.
- Al reiniciar la aplicación, el proyecto conserva sus artefactos, ejecuciones y último estado conocido.

## 13. Decisiones abiertas

1. ¿La primera meta es exclusivamente una herramienta personal o desde el principio se planea distribuirla?
2. ¿Qué ejecutor se valida primero: Claude Code, Codex o uno primero y el segundo después?
3. ¿La aplicación web de validación será una demo visual o ejecutará el mismo backend local?
4. ¿Qué sistemas operativos se priorizan para la primera versión?
5. ¿El primer flujo trabaja sobre repositorios de software solamente o también sobre proyectos no técnicos?
6. ¿Qué acciones puede autorizar automáticamente el usuario y cuáles siempre requieren aprobación?
7. ¿Cómo se mostrarán límites de plan cuando solo exista una vista manual o un enlace al panel oficial?

## 14. Fuentes técnicas de partida

- [Claude Code programático: CLI, streaming y metadatos](https://code.claude.com/docs/en/headless)
- [Claude Code: uso legal y autenticación en productos](https://code.claude.com/docs/en/legal-and-compliance)
- [Hooks de Claude Code](https://code.claude.com/docs/en/hooks-guide)
- [Codex como plataforma y app-server](https://developers.openai.com/blog/codex-as-a-platform)
- [Sign in with ChatGPT para apps locales/open source](https://developers.openai.com/siwc/token-sharing-open-source)
- [Wails](https://wails.io/)
- [Svelte Flow](https://svelteflow.dev/)

