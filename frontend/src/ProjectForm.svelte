<!--
  Nuevo proyecto. Dos caminos:
  · Carpeta existente: si no es un repositorio git (o no tiene commits) se prepara sola.
  · Desde cero: describes qué quieres y Mission Control crea la carpeta, el repositorio
    y la primera tarea para que el equipo construya la base.
-->
<script lang="ts">
  import { onMount } from "svelte";
  import { api, errMsg, type RepoInfo } from "./lib/api";
  import Icon from "./lib/Icon.svelte";
  import Modal from "./lib/Modal.svelte";

  let { onclose, oncreated }: { onclose: () => void; oncreated: (id: string) => void } = $props();

  let mode = $state<"existing" | "new">("existing");
  let error = $state("");
  let busy = $state(false);

  // ---------- carpeta existente ----------
  let info = $state<RepoInfo | null>(null);
  let name = $state("");
  let branch = $state("");
  let testCommand = $state("");
  let runCommand = $state("");

  async function pick() {
    error = "";
    try {
      const dir = await api.PickFolder();
      if (!dir) return;
      const i = await api.InspectRepo(dir);
      info = i;
      name = name || i.name;
      branch = i.branch;
      testCommand = i.detected.testCommand;
      runCommand = i.detected.runCommand;
    } catch (e) {
      error = errMsg(e);
    }
  }

  const ready = $derived(info && info.isRepo && info.hasCommits);
  const detached = $derived(ready && !info?.branch);
  const stackText = $derived.by(() => {
    const d = info?.detected;
    if (!d) return "";
    if (d.empty) return "La carpeta está vacía: el equipo puede construir el proyecto desde la primera tarea.";
    if (!d.stack) return "No reconozco el tipo de proyecto; puedes indicar cómo levantarlo más abajo.";
    return `Detectado: ${d.stack}${d.dir ? ` (en ${d.dir}/)` : ""}${d.static ? " · se servirá como sitio estático" : ""}.`;
  });

  async function saveExisting() {
    const p = await api.CreateProject(name, info!.root, branch, testCommand, runCommand);
    oncreated(p.id);
  }

  // ---------- desde cero ----------
  let newName = $state("");
  let description = $state("");
  let parent = $state("");
  let startNow = $state(true);

  onMount(async () => {
    try {
      parent = await api.DefaultProjectsDir();
    } catch {}
  });

  async function pickParent() {
    error = "";
    try {
      const dir = await api.PickParentFolder();
      if (dir) parent = dir;
    } catch (e) {
      error = errMsg(e);
    }
  }

  const folder = $derived(newName.replace(/[<>:"/\\|?*]/g, "").trim().replace(/[. ]+$/, ""));
  const target = $derived(parent && folder ? `${parent.replace(/[\\/]+$/, "")}\\${folder}` : "");

  async function saveNew() {
    const r = await api.CreateNewProject(parent, newName, description, startNow && !!description.trim());
    oncreated(r.project.id);
  }

  async function save(ev: SubmitEvent) {
    ev.preventDefault();
    busy = true;
    error = "";
    try {
      await (mode === "existing" ? saveExisting() : saveNew());
    } catch (e) {
      error = errMsg(e);
    } finally {
      busy = false;
    }
  }

  const canSave = $derived(
    !busy && (mode === "existing" ? !!info && !detached : !!folder && !!parent)
  );
</script>

<Modal title="Nuevo proyecto" {onclose} width={600}>
  <form class="col" style="gap:14px" onsubmit={save}>
    <div class="seg" role="tablist">
      <button type="button" role="tab" class:on={mode === "existing"} aria-selected={mode === "existing"} onclick={() => (mode = "existing")}>
        <Icon name="folder" size={14} /> Usar una carpeta
      </button>
      <button type="button" role="tab" class:on={mode === "new"} aria-selected={mode === "new"} onclick={() => (mode = "new")}>
        <Icon name="spark" size={14} /> Empezar desde cero
      </button>
    </div>

    {#if mode === "existing"}
      <label class="field">Carpeta del proyecto
        <div class="row">
          <input class="mono" value={info?.root ?? ""} placeholder="C:\ruta\a\tu\proyecto" readonly />
          <button type="button" class="btn" onclick={pick}><Icon name="folder" /> Elegir…</button>
        </div>
      </label>

      {#if info}
        <div class="status">
          {#if detached}
            <p class="warn">El repositorio no está en ninguna rama (HEAD desacoplado). Haz checkout de una rama (p. ej. <code>main</code>) y vuelve a elegir la carpeta.</p>
          {:else if ready}
            <p><span class="okmark">✓</span> Repositorio git · rama <code>{info.branch}</code></p>
          {:else if info.isRepo}
            <p>El repositorio aún no tiene commits. Al crear el proyecto haré el <strong>commit inicial</strong> con los archivos actuales.</p>
          {:else}
            <p>Esta carpeta todavía no es un repositorio git. Al crear el proyecto la preparo yo:
              <code>git init</code> (rama <code>main</code>), un <code>.gitignore</code> básico (sin <code>node_modules</code> ni <code>.env</code>) y un commit inicial con lo que haya.</p>
          {/if}
          {#if stackText}<p class="soft">{stackText}</p>{/if}
        </div>

        <div class:grid2={ready}>
          <label class="field">Nombre <input bind:value={name} placeholder="Mi proyecto" /></label>
          {#if ready}
            <label class="field">Rama base <input class="mono" bind:value={branch} placeholder="main" /></label>
          {/if}
        </div>
        <label class="field">Comando de pruebas (opcional)
          <input class="mono" bind:value={testCommand} placeholder="npm test · go test ./... · pytest" />
          <span class="hint">Si falla, el trabajo vuelve al programador automáticamente.</span>
        </label>
        <label class="field">Comando para levantarlo (opcional)
          <input class="mono" bind:value={runCommand} placeholder="Automático" />
          <span class="hint">Lo usa el botón «Levantar». Vacío = lo deduzco de los archivos.</span>
        </label>
      {/if}
    {:else}
      <label class="field">Nombre del proyecto <input bind:value={newName} placeholder="Cartelera de cine" /></label>
      <label class="field">¿Qué quieres construir?
        <textarea bind:value={description} rows="5" placeholder="Una web de cartelera de cine con React: lista de películas de la semana con póster y horarios, ficha de cada película y modo oscuro."></textarea>
        <span class="hint">Se convierte en la primera tarea del equipo. Puedes dejarlo vacío y crear tareas después.</span>
      </label>
      <label class="field">Dónde crearlo
        <div class="row">
          <input class="mono" bind:value={parent} placeholder="C:\proyectos" />
          <button type="button" class="btn" onclick={pickParent}><Icon name="folder" /> Elegir…</button>
        </div>
        {#if target}<span class="hint">Se creará <span class="mono">{target}</span> con su repositorio git listo.</span>{/if}
      </label>
      <label class="check">
        <input type="checkbox" bind:checked={startNow} disabled={!description.trim()} />
        <span>Que el equipo empiece ya a construirlo</span>
      </label>
    {/if}

    {#if mode === "existing" || !description.trim()}
      <p class="hint">El equipo empieza con planificador y revisor activos; puedes cambiarlo en los ajustes del proyecto.</p>
    {/if}
    {#if error}<p class="error-box">{error}</p>{/if}
    <div class="row" style="justify-content:flex-end">
      <button type="button" class="btn ghost" onclick={onclose}>Cancelar</button>
      <button class="btn primary" disabled={!canSave}>
        {busy ? "Preparando…" : mode === "new" && startNow && description.trim() ? "Crear y empezar" : "Crear proyecto"}
      </button>
    </div>
  </form>
</Modal>

<style>
  .seg { display: grid; grid-template-columns: 1fr 1fr; gap: 4px; background: var(--surface-2); border-radius: var(--r); padding: 3px; }
  .seg button { display: inline-flex; align-items: center; justify-content: center; gap: 6px; font: inherit; font-size: 12.5px; font-weight: 600; color: var(--text-2); background: none; border: 0; border-radius: calc(var(--r) - 3px); padding: 7px 10px; cursor: pointer; }
  .seg button:hover { color: var(--text); }
  .seg button.on { background: var(--surface); color: var(--text); box-shadow: var(--shadow); }
  .status { display: grid; gap: 4px; font-size: 12.5px; background: var(--surface-2); border-radius: var(--r-s); padding: 9px 11px; }
  .status code { font-family: var(--font-mono); font-size: 11.5px; }
  .status .warn { color: var(--warn); }
  .status .soft { font-size: 12px; }
  .okmark { color: var(--ok); font-weight: 700; }
  .grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
  .check { display: flex; align-items: center; gap: 8px; font-size: 13px; cursor: pointer; }
  .check input { width: 16px; height: 16px; accent-color: var(--primary); }
  textarea { resize: vertical; }
</style>
