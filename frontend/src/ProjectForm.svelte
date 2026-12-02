<script lang="ts">
  import { api, errMsg } from "./lib/api";

  let { onclose, oncreated }: { onclose: () => void; oncreated: (id: string) => void } = $props();

  let path = $state("");
  let name = $state("");
  let branch = $state("");
  let testCommand = $state("");
  let error = $state("");
  let busy = $state(false);

  async function pick() {
    error = "";
    try {
      const dir = await api.PickFolder();
      if (!dir) return;
      const info = await api.InspectRepo(dir);
      path = info.root;
      if (!name) name = info.name;
      branch = info.branch;
    } catch (e) {
      error = errMsg(e);
    }
  }

  async function save(ev: SubmitEvent) {
    ev.preventDefault();
    busy = true;
    error = "";
    try {
      const p = await api.CreateProject(name, path, branch, testCommand);
      oncreated(p.id);
    } catch (e) {
      error = errMsg(e);
    } finally {
      busy = false;
    }
  }
</script>

<div class="backdrop" role="presentation" onclick={onclose}></div>
<form class="card modal" onsubmit={save}>
  <h2>Nuevo proyecto</h2>

  <label>Repositorio git
    <div class="row">
      <input class="mono" bind:value={path} placeholder="C:\ruta\a\tu\repo" readonly />
      <button type="button" onclick={pick}>Elegir…</button>
    </div>
  </label>
  <label>Nombre <input bind:value={name} placeholder="Mi proyecto" /></label>
  <label>Rama base <input class="mono" bind:value={branch} placeholder="main" /></label>
  <label>Comando de pruebas (opcional)
    <input class="mono" bind:value={testCommand} placeholder="npm test · go test ./... · pytest" />
    <span class="hint">Se ejecuta en el worktree al terminar el agente. Si falla, la tarea no pasa a revisión.</span>
  </label>

  {#if error}<p class="error">{error}</p>{/if}

  <div class="row end">
    <button type="button" onclick={onclose}>Cancelar</button>
    <button class="primary" disabled={!path || busy}>Crear proyecto</button>
  </div>
</form>

<style>
  .backdrop { position: fixed; inset: 0; background: rgba(28, 25, 23, .25); }
  .modal { position: fixed; top: 12vh; left: 50%; transform: translateX(-50%); width: min(560px, 92vw); padding: 22px; display: grid; gap: 14px; box-shadow: 0 20px 50px rgba(0,0,0,.15); }
  .end { justify-content: flex-end; }
  .hint { font-size: 12px; }
</style>
