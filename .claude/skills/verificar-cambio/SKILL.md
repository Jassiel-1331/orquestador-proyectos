---
name: verificar-cambio
description: Verifica un cambio de Mission Control antes de abrir o fusionar un PR - vet, pruebas, svelte-check, build y prueba visual en modo demo. Úsala tras editar código Go o Svelte.
---

# Verificar un cambio

1. `gofmt -l internal *.go` no debe listar nada; `go vet ./...`.
2. `go test -count=1 ./internal/...`. Si tocaste `runner` o `claude` y la persona lo autoriza
   (consume cuota), `$env:MC_E2E='1'; go test ./internal/runner -run TestEndToEnd -v`.
3. Si cambiaron métodos de `MissionService`: `wails3 generate bindings -clean=true -ts`.
4. `cd frontend; npm run check -- --threshold error; npm run build`.
5. Interfaz: levanta Vite (`npm run dev` en `frontend`) y abre `http://localhost:9245/?demo`
   (el modo demo usa `src/lib/demo.ts`). Comprueba el flujo tocado y que no haya errores en
   consola. Captura de pantalla como evidencia.
6. Si el cambio afecta a git o a procesos, pruébalo también con la app real en un repo de
   prueba, con `MISSIONCONTROL_DATA` apuntando a una carpeta temporal para no tocar los datos
   de la persona.
7. Resume qué verificaste y qué no pudiste verificar.
