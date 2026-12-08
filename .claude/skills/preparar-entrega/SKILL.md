---
name: preparar-entrega
description: Prepara una entrega o versión de Mission Control - pruebas, build de producción, CHANGELOG, specs y trazabilidad con la rúbrica. Úsala cuando pidan "preparar la entrega", "cerrar versión" o "revisar que esté todo para la presentación".
---

# Preparar una entrega

1. **Estado del repo**: `git status` limpio, en `main` actualizado (`git pull`). Lista los PRs
   abiertos (`gh pr list`) y los issues abiertos con etiqueta `entregable`.
2. **Verificación**:
   - `go vet ./...` y `go test -count=1 ./internal/...`
   - `cd frontend; npm run check -- --threshold error; npm run build`
   - Build de producción:
     ```powershell
     cd build; wails3 generate syso -arch amd64 -icon windows/icon.ico -manifest windows/wails.exe.manifest -info windows/info.json -out ../wails_windows_amd64.syso; cd ..
     go build -tags production -trimpath -buildvcs=false -ldflags="-w -s -H windowsgui" -o bin/missioncontrol.exe .
     Remove-Item *.syso
     ```
3. **Documentación**: `CHANGELOG.md` con la versión y enlaces a issues/PRs; revisa que
   `specs/acceptance-criteria.md` apunte a pruebas que existen (`grep -n "^func Test"`);
   actualiza métricas en `specs/ai-log.md`.
4. **Rúbrica** (proyecto final): repo con ramas, issues, commits humano/agente y PRs; pruebas
   automatizadas; historial de cambios; modelo de datos; diagrama final; README; AI log;
   specs (outcome, architecture, business-rules, api, acceptance-criteria, ai-log); MCP;
   skills. Marca lo que falte y crea un issue por cada hueco.
5. **Demo**: sigue `docs/entrega-final/guion-demo.md` y comprueba el plan B (modo demo).
6. Informa qué pasó, qué falló (con salida) y qué queda pendiente. No fusiones ni publiques
   sin que la persona lo pida.
