<script lang="ts">
  import { api, errMsg } from "./lib/api";
  import Icon from "./lib/Icon.svelte";
  import Modal from "./lib/Modal.svelte";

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

<Modal title="Nuevo proyecto" {onclose}>
  <form class="col" style="gap:14px" onsubmit={save}>
    <label class="field">Repositorio git
      <div class="row">
        <input class="mono" bind:value={path} placeholder="C:\ruta\a\tu\repo" readonly />
        <button type="button" class="btn" onclick={pick}><Icon name="folder" /> Elegir…</button>
      </div>
    </label>
    <label class="field">Nombre <input bind:value={name} placeholder="Mi proyecto" /></label>
    <label class="field">Rama base <input class="mono" bind:value={branch} placeholder="main" /></label>
    <label class="field">Comando de pruebas (opcional)
      <input class="mono" bind:value={testCommand} placeholder="npm test · go test ./... · pytest" />
      <span class="hint">Si falla, el trabajo vuelve al programador automáticamente.</span>
    </label>
    <p class="hint">El equipo empieza con planificador y revisor activos; puedes cambiarlo en los ajustes del proyecto.</p>
    {#if error}<p class="error-box">{error}</p>{/if}
    <div class="row" style="justify-content:flex-end">
      <button type="button" class="btn ghost" onclick={onclose}>Cancelar</button>
      <button class="btn primary" disabled={!path || busy}>Crear proyecto</button>
    </div>
  </form>
</Modal>
