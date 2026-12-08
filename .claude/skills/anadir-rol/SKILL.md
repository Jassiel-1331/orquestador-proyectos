---
name: anadir-rol
description: Añade un rol nuevo al equipo de agentes de Mission Control (p. ej. "documentador" o "seguridad") de punta a punta - store, runner, prompts, interfaz, specs y pruebas. Úsala cuando pidan un agente o rol nuevo en el pipeline.
---

# Añadir un rol al equipo

Antes de escribir código, acuerda con la persona: qué hace el rol, si es de **solo lectura**
(como planificador y revisor) o edita, dónde va en el pipeline, si es opcional por proyecto y
qué devuelve (texto o JSON con esquema).

1. **Store** (`internal/store/store.go`): constante `RoleX`; si es opcional, columna
   `use_x` en `projects` añadida con `addColumn` (nunca cambies el `CREATE TABLE`) y campo en
   `Project`, scan, insert y update.
2. **Prompt** (`internal/runner/prompts.go`): función `xPrompt(...)` en español; si devuelve
   JSON, esquema y tipo Go para parsearlo.
3. **Runner** (`internal/runner/runner.go`): `xStep(...)` siguiendo `reviewStep`: `newStep`,
   `runClaude` con `claude.Options{ReadOnly: …, JSONSchema: …}`, `closeStep` con el estado
   adecuado y `r.event(...)`. Insértalo en `pipeline`. Si puede devolver trabajo al programador,
   respeta `MaxFixes` (RN-04) y emite `handoff.returned`.
4. **Mensajes de commit**: añade el rol a `teamRoles` en `commits.go` y a su prueba.
5. **MCP**: añade el nombre legible en `roleName` (`internal/mcpserver`).
6. **Interfaz**: rol en `frontend/src/lib` (nombre, glifo, orden de carriles), ajustes del
   proyecto si es opcional, y un guion en `demo.ts` para verlo en modo demo. Sin bordes de color.
7. **Bindings**: `wails3 generate bindings -clean=true -ts`.
8. **Specs**: `business-rules.md` (RN-01/RN-02), `api.md` si cambia algo, `data-model.md`
   (columna y rol), criterio en `acceptance-criteria.md`; entrada en `CHANGELOG.md`.
9. **Verifica**: `go test ./internal/...`, `npm run check`, y el carril nuevo en modo demo.
