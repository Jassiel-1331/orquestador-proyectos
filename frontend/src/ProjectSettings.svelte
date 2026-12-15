<!-- Ajustes del proyecto y composición del equipo. -->
<script lang="ts">
  import { api, errMsg, type Inventory, type Project } from "./lib/api";
  import Glyph from "./lib/Glyph.svelte";
  import Modal from "./lib/Modal.svelte";

  let { project, onclose, onsaved, ondeleted }: { project: Project; onclose: () => void; onsaved: () => void; ondeleted: () => void } = $props();

  // svelte-ignore state_referenced_locally
  let p = $state({ ...project }); // copia editable
  let error = $state("");
  let busy = $state(false);
  let confirmDelete = $state(false);

  async function save(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    error = "";
    try {
      await api.UpdateProject(p as Project);
      onsaved();
    } catch (err) {
      error = errMsg(err);
    } finally {
      busy = false;
    }
  }

  let detecting = $state(false);
  let detected = $state("");
  // Vuelve a mirar el repositorio (p. ej. después de que el equipo lo construyera).
  async function detect() {
    detecting = true;
    try {
      const d = await api.DetectCommands(project.id);
      if (d.runCommand) p.runCommand = d.runCommand;
      else if (d.static) p.runCommand = "";
      if (d.testCommand && !p.testCommand) p.testCommand = d.testCommand;
      detected = d.stack
        ? `Detectado: ${d.stack}${d.static ? " · se servirá como sitio estático" : ""}${d.runCommand || d.static ? "" : " · no encontré cómo levantarlo"}`
        : "No reconozco el tipo de proyecto; escribe el comando a mano.";
    } catch (err) {
      error = errMsg(err);
    } finally {
      detecting = false;
    }
  }

  // Skills que el equipo puede usar en este proyecto.
  let inv = $state<Inventory | null>(null);
  let showSkills = $state(false);
  $effect(() => {
    api.ListSkills(project.id).then((i) => (inv = i)).catch(() => (inv = null));
  });
  const installed = $derived(inv?.installed ?? []);
  const catalog = $derived(inv?.catalog ?? []);

  async function remove() {
    try {
      await api.DeleteProject(project.id);
      ondeleted();
    } catch (err) {
      error = errMsg(err);
    }
  }
</script>

<Modal title="Ajustes del proyecto" {onclose} width={600}>
  <form class="col" style="gap:14px" onsubmit={save}>
    <div class="grid2">
      <label class="field">Nombre <input bind:value={p.name} /></label>
      <label class="field">Rama base <input class="mono" bind:value={p.baseBranch} /></label>
    </div>
    <label class="field">Repositorio <input class="mono" value={p.repoPath} readonly /></label>
    <label class="field">Comando de pruebas
      <input class="mono" bind:value={p.testCommand} placeholder="npm test · go test ./... · pytest" />
      <span class="hint">Vacío = sin carril de pruebas. Se ejecuta en el worktree tras cada entrega del programador.</span>
    </label>
    <label class="field">Comando para levantarlo
      <div class="row">
        <input class="mono" bind:value={p.runCommand} placeholder="Automático · npm run dev · go run . · python app.py" />
        <button type="button" class="btn" onclick={detect} disabled={detecting}>Detectar</button>
      </div>
      <span class="hint">{detected || "Vacío = RepoHive lo deduce de los archivos del proyecto (e instala dependencias si faltan)."}</span>
    </label>

    <fieldset>
      <legend class="eyebrow">Equipo</legend>
      <label class="toggle">
        <Glyph kind="constellation" phase={p.usePlanner ? "analyzing" : "queued"} idle={!p.usePlanner} size={30} badge={false} />
        <span class="grow"><strong>Planificador</strong><span class="hint">Explora el repo y propone un plan antes de programar.</span></span>
        <input type="checkbox" bind:checked={p.usePlanner} />
      </label>
      <label class="toggle">
        <Glyph kind="radar" phase={p.useReviewer ? "analyzing" : "queued"} idle={!p.useReviewer} size={30} badge={false} />
        <span class="grow"><strong>Revisor</strong><span class="hint">Lee el diff y puede devolver el trabajo con cambios concretos.</span></span>
        <input type="checkbox" bind:checked={p.useReviewer} />
      </label>
      <label class="toggle">
        <Glyph kind="sonar" phase={p.allowWeb ? "analyzing" : "queued"} idle={!p.allowWeb} size={30} badge={false} />
        <span class="grow"><strong>Permitir internet al programador</strong><span class="hint">Puede buscar y leer páginas web (WebSearch, WebFetch), por ejemplo para documentación o imágenes. No ejecuta comandos de red.</span></span>
        <input type="checkbox" bind:checked={p.allowWeb} />
      </label>
      <div class="grid2">
        <label class="field">Correcciones automáticas
          <input type="number" min="0" max="5" bind:value={p.maxFixes} />
          <span class="hint">Veces que pruebas/revisor pueden devolver el trabajo antes de pedirte ayuda.</span>
        </label>
        <label class="field">Modelo
          <select bind:value={p.model}>
            <option value="">El del CLI (por defecto)</option>
            <option value="haiku">Haiku · rápido y económico</option>
            <option value="sonnet">Sonnet · equilibrado</option>
            <option value="opus">Opus · el más capaz</option>
          </select>
        </label>
      </div>
    </fieldset>

    <fieldset>
      <legend class="eyebrow">Skills</legend>
      <span class="hint">Guías especializadas de Claude Code (diseño de interfaces, documentos, pruebas, convenciones…). El planificador elige las que la tarea o tu diseño requieren y el programador las sigue.</span>
      <label class="field">Qué puede usar el equipo
        <select bind:value={p.skills}>
          <option value="catalogo">Instaladas y del catálogo, según la tarea (recomendado)</option>
          <option value="instaladas">Solo las instaladas</option>
          <option value="no">Ninguna</option>
        </select>
      </label>
      <span class="hint">
          {#if inv}
            {installed.length} instaladas · {catalog.length} en el catálogo de plugins{p.skills === "catalogo" ? " (se cargan solo para la tarea que las necesita, sin instalarlas)" : ""}.
            <button type="button" class="link" onclick={() => (showSkills = !showSkills)}>{showSkills ? "Ocultar" : "Ver cuáles"}</button>
          {:else}Buscando skills…{/if}
      </span>
      {#if showSkills && inv}
        <div class="skill-list">
          {#each [...installed, ...(p.skills === "catalogo" ? catalog : [])] as s (s.source + s.id)}
            <div class="sk" title={s.description}>
              <span class="mono">{s.name}</span>
              <span class="src">{s.source === "catalogo" ? s.origin : s.source}</span>
              <span class="desc">{s.description}</span>
            </div>
          {:else}
            <span class="hint">No encontré skills. Puedes añadirlas en .claude/skills del repositorio.</span>
          {/each}
        </div>
      {/if}
    </fieldset>

    {#if error}<p class="error-box">{error}</p>{/if}

    <div class="row">
      {#if confirmDelete}
        <span class="soft" style="font-size:12.5px">¿Quitar el proyecto? El repositorio no se toca.</span>
        <button type="button" class="btn danger" onclick={remove}>Sí, quitar</button>
        <button type="button" class="btn ghost" onclick={() => (confirmDelete = false)}>No</button>
      {:else}
        <button type="button" class="btn ghost danger" onclick={() => (confirmDelete = true)}>Quitar proyecto</button>
      {/if}
      <span class="grow"></span>
      <button type="button" class="btn ghost" onclick={onclose}>Cancelar</button>
      <button class="btn primary" disabled={busy}>Guardar</button>
    </div>
  </form>
</Modal>

<style>
  .grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
  fieldset { border: 1px solid var(--line); border-radius: var(--r-l); padding: 10px 14px 14px; display: grid; gap: 10px; margin: 0; }
  legend { padding: 0 6px; }
  .toggle { display: flex; align-items: center; gap: 12px; cursor: pointer; }
  .toggle .grow { display: grid; }
  .toggle input { width: 18px; height: 18px; accent-color: var(--primary); }
  .link { background: none; border: 0; padding: 0; color: var(--primary); cursor: pointer; font: inherit; }
  .skill-list { max-height: 210px; overflow: auto; display: grid; gap: 2px; margin: 0 -6px; }
  .sk { display: grid; grid-template-columns: auto 1fr; column-gap: 8px; padding: 5px 6px; border-radius: 6px; font-size: 12px; }
  .sk:hover { background: var(--surface-2); }
  .sk .src { color: var(--text-3); font-size: 11px; justify-self: end; }
  .sk .desc { grid-column: 1 / -1; color: var(--text-2); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
</style>
