# Cómo se trabaja en este repositorio

Este proyecto se construye con un equipo mixto: **una persona (director del proyecto)** y
**agentes de IA** (Claude Code). Para que cada cambio sea trazable, se siguen estas reglas.

## Flujo

1. Todo trabajo nace de un **issue** (funcionalidad, error, documentación o tarea).
2. Se trabaja en una **rama** con prefijo según el tipo:
   `feat/…` funcionalidad · `fix/…` corrección · `docs/…` documentación · `ci/…` automatización · `test/…` pruebas.
3. Se abre un **pull request** hacia `main` que cierra el issue (`Closes #N`).
4. El **CI** (GitHub Actions) ejecuta las pruebas y el chequeo de tipos.
5. La persona revisa y **fusiona**. Nada llega a `main` sin su aprobación.

## Commits identificables: humano vs. agente

Los mensajes siguen [Conventional Commits](https://www.conventionalcommits.org/es/) en español:
`tipo(ámbito): descripción` — p. ej. `feat(lienzo): subagentes en vivo`.

| Autoría | Cómo se reconoce |
|---|---|
| **Humano** | Commit sin trailers de agente. |
| **Agente** (Claude Code, trabajando a petición del humano) | Trailers `Agent: Claude Code` y `Co-Authored-By: Claude …`. GitHub muestra a Claude como coautor. |
| **Agente de Mission Control** (en los repositorios que la app gestiona) | Autor `Mission Control · agente programador` con trailers `Agent`, `Agent-Roles`, `Task`, `Run`, `Attempt`; la fusión la firma la persona que aprobó, con `Approved-by`. Ver `internal/runner/commits.go`. |

Los cuatro commits anteriores a esta convención (del 1 al 4 de diciembre) no llevan trailers,
pero también los escribió el agente; ver el [AI Development Log](specs/ai-log.md).

Los pull requests llevan la etiqueta **`agente`** o **`humano`** según quién hizo el trabajo, y
en la descripción se indica qué decidió la persona (alcance, revisión, aprobación).

## Pruebas

```powershell
go test ./internal/...                      # pruebas unitarias del núcleo
npm --prefix frontend run check             # tipos de la interfaz (svelte-check)
```

El CI ejecuta lo mismo en cada pull request.
