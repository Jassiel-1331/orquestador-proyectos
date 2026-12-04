<!--
  Crear o editar una tarea. Además de escribirla a mano, se puede cargar un documento
  (PDF, TXT, Markdown o imagen): Claude lo lee junto con el repositorio y propone las
  tareas; el documento queda como referencia para todo el equipo.
-->
<script lang="ts">
  import { onDestroy } from "svelte";
  import { api, errMsg, type Task } from "./lib/api";
  import Glyph from "./lib/Glyph.svelte";
  import Icon from "./lib/Icon.svelte";
  import Modal from "./lib/Modal.svelte";
  import { prefs } from "./lib/prefs.svelte";

  let {
    projectId,
    task = null,
    onclose,
    onsaved,
  }: { projectId: string; task?: Task | null; onclose: () => void; onsaved: (id: string, start: boolean) => void } = $props();

  // svelte-ignore state_referenced_locally
  let title = $state(task?.title ?? "");
  // svelte-ignore state_referenced_locally
  let goal = $state(task?.goal ?? "");
  // svelte-ignore state_referenced_locally
  let acceptance = $state(task?.acceptance ?? "");
  // svelte-ignore state_referenced_locally
  let doc = $state(task?.reference ?? "");
  // svelte-ignore state_referenced_locally
  let attach = $state(true);
  let hint = $state("");
  let error = $state("");
  let busy = $state(false);

  type Draft = { title: string; goal: string; acceptance: string };
  let drafts = $state<Draft[] | null>(null);
  let notes = $state("");
  let picked = $state(-1);
  let drafting = $state(false);
  let elapsed = $state(0);
  let timer: ReturnType<typeof setInterval> | undefined;
  onDestroy(() => clearInterval(timer));

  const docName = $derived(doc.split(/[\\/]/).pop() ?? doc);
  const docDir = $derived(doc.slice(0, Math.max(0, doc.length - docName.length - 1)));
  const docExt = $derived((docName.split(".").pop() ?? "").toUpperCase());
  const reference = $derived(doc && attach ? doc : "");

  async function pickDoc() {
    error = "";
    try {
      const p = await api.PickDocument();
      if (!p) return;
      doc = p;
      drafts = null;
      notes = "";
      picked = -1;
    } catch (e) {
      error = errMsg(e);
    }
  }

  function removeDoc() {
    doc = "";
    drafts = null;
    notes = "";
    picked = -1;
  }

  async function draft() {
    error = "";
    drafting = true;
    elapsed = 0;
    timer = setInterval(() => elapsed++, 1000);
    try {
      const r = await api.DraftTasksFromDocument(projectId, doc, hint);
      drafts = r.tasks ?? [];
      notes = r.notes;
      if (drafts.length) use(0);
    } catch (e) {
      error = errMsg(e);
    } finally {
      clearInterval(timer);
      drafting = false;
    }
  }

  function use(i: number) {
    if (!drafts) return;
    picked = i;
    title = drafts[i].title;
    goal = drafts[i].goal;
    acceptance = drafts[i].acceptance;
  }

  async function save(start: boolean) {
    busy = true;
    error = "";
    try {
      if (task) {
        await api.UpdateTask(task.id, title, goal, acceptance, reference);
        onsaved(task.id, start);
      } else {
        const t = await api.CreateTask(projectId, title, goal, acceptance, reference);
        onsaved(t.id, start);
      }
    } catch (e) {
      error = errMsg(e);
    } finally {
      busy = false;
    }
  }

  async function createAll() {
    if (!drafts) return;
    busy = true;
    error = "";
    try {
      // Respeta lo que la persona haya editado en la propuesta seleccionada.
      const list = drafts.map((d, i) => (i === picked ? { title, goal, acceptance } : d));
      let first = "";
      for (const d of list) {
        const t = await api.CreateTask(projectId, d.title, d.goal, d.acceptance, reference);
        first ||= t.id;
      }
      onsaved(first, false);
    } catch (e) {
      error = errMsg(e);
    } finally {
      busy = false;
    }
  }
</script>

<Modal title={task ? "Editar tarea" : "Nueva tarea"} {onclose} width={720}>
  <div class="col" style="gap:16px">
    <!-- documento -->
    {#if !doc}
      <button class="drop" onclick={pickDoc}>
        <span class="drop-icon"><Icon name="file" size={22} /></span>
        <span class="grow">
          <strong>{prefs.friendly ? "¿Tienes un documento con lo que necesitas?" : "Cargar un documento de requisitos"}</strong>
          <span>PDF, TXT, Markdown o imagen. Claude lo lee junto con tu proyecto y rellena la tarea por ti.</span>
        </span>
        <span class="btn sm">Elegir archivo…</span>
      </button>
    {:else}
      <section class="doc">
        <div class="doc-row">
          <span class="ext">{docExt}</span>
          <span class="grow">
            <strong class="ellipsis" title={doc}>{docName}</strong>
            <span class="mono muted ellipsis">{docDir}</span>
          </span>
          <button class="btn sm ghost" onclick={pickDoc} disabled={drafting}>Cambiar</button>
          <button class="icon-btn" onclick={removeDoc} disabled={drafting} aria-label="Quitar documento"><Icon name="x" size={14} /></button>
        </div>

        <label class="check">
          <input type="checkbox" bind:checked={attach} />
          <span>Usarlo como referencia del equipo <span class="muted">(el planificador, el programador y el revisor lo consultan)</span></span>
        </label>

        {#if drafting}
          <div class="thinking">
            <Glyph kind="constellation" phase="analyzing" size={40} badge={false} />
            <span class="grow">
              <strong>Leyendo el documento y tu repositorio…</strong>
              <span class="muted">Suele tardar menos de un minuto · {elapsed} s</span>
            </span>
          </div>
        {:else if drafts}
          {#if notes}<p class="notes selectable">{notes}</p>{/if}
          {#if drafts.length > 1}
            <span class="eyebrow">El documento propone {drafts.length} tareas · elige una para revisarla</span>
          {/if}
          <div class="drafts">
            {#each drafts as d, i}
              <button class="draft" class:on={picked === i} onclick={() => use(i)}>
                <span class="num">{i + 1}</span>
                <span class="grow">
                  <strong class="ellipsis">{d.title}</strong>
                  <span class="ellipsis muted">{d.goal}</span>
                </span>
              </button>
            {/each}
          </div>
          <button class="btn sm ghost again" onclick={draft}>Volver a proponer</button>
        {:else if !task}
          <div class="row">
            <input bind:value={hint} placeholder="Indicaciones para el análisis (opcional): p. ej. «solo la sección 3»" />
            <button class="btn primary" onclick={draft}><Icon name="spark" /> Proponer tareas</button>
          </div>
        {/if}
      </section>
    {/if}

    <!-- campos -->
    <label class="field">{prefs.friendly ? "¿Qué necesitas?" : "Título"}
      <input bind:value={title} placeholder="Ej.: Añadir modo oscuro a la página de ajustes" />
    </label>
    <label class="field">{prefs.friendly ? "Cuéntalo con más detalle" : "Objetivo"}
      <textarea bind:value={goal} rows="5" placeholder="Qué debe lograr el cambio y cualquier contexto útil."></textarea>
    </label>
    <label class="field">{prefs.friendly ? "¿Cómo sabremos que está bien?" : "Criterios de aceptación"}
      <textarea bind:value={acceptance} rows="4" placeholder="- El botón cambia el tema&#10;- Las pruebas pasan"></textarea>
      <span class="hint">El revisor y las pruebas usan esto para decidir si el trabajo está listo.</span>
    </label>

    {#if error}<p class="error-box">{error}</p>{/if}

    <div class="row" style="justify-content:flex-end">
      {#if drafts && drafts.length > 1 && !task}
        <button class="btn" disabled={busy || drafting} onclick={createAll}>Crear las {drafts.length} como pendientes</button>
        <span class="grow"></span>
      {/if}
      <button type="button" class="btn ghost" onclick={onclose}>Cancelar</button>
      <button class="btn" disabled={busy || drafting || !title.trim()} onclick={() => save(false)}>Guardar</button>
      <button class="btn primary" disabled={busy || drafting || !title.trim()} onclick={() => save(true)}>Guardar e iniciar</button>
    </div>
  </div>
</Modal>

<style>
  .drop {
    display: flex;
    align-items: center;
    gap: 14px;
    width: 100%;
    padding: 14px 16px;
    background: var(--surface-2);
    border: 1px dashed var(--line-2);
    border-radius: var(--r-l);
    font: inherit;
    color: inherit;
    text-align: left;
    cursor: pointer;
    transition: background-color .15s, border-color .15s;
  }
  .drop:hover { background: var(--surface-3); border-color: var(--text-3); }
  .drop .grow { display: grid; gap: 2px; }
  .drop strong { font-family: var(--font-head); font-size: 13.5px; }
  .drop .grow span { font-size: 12px; color: var(--text-3); }
  .drop-icon { display: grid; place-items: center; width: 42px; height: 42px; border-radius: var(--r); background: var(--surface-4); color: var(--text-2); flex: none; }

  .doc { display: flex; flex-direction: column; gap: 10px; padding: 12px 14px; background: var(--surface-2); border-radius: var(--r-l); }
  .doc-row { display: flex; align-items: center; gap: 10px; }
  .doc-row .grow { display: grid; min-width: 0; }
  .doc-row strong { font-size: 13px; }
  .doc-row .mono { font-size: 11px; }
  .ext { flex: none; font-family: var(--font-mono); font-size: 10px; font-weight: 700; padding: 6px 7px; border-radius: 6px; background: var(--surface-4); color: var(--text-2); }

  .check { display: flex; gap: 8px; align-items: flex-start; font-size: 12.5px; color: var(--text-2); cursor: pointer; }
  .check input { width: 15px; height: 15px; margin-top: 2px; accent-color: var(--primary); }

  .thinking { display: flex; align-items: center; gap: 12px; padding: 4px 2px; animation: mc-fade .3s ease; }
  .thinking .grow { display: grid; font-size: 12.5px; }

  .notes { font-size: 12.5px; color: var(--text-2); background: var(--surface); border-radius: var(--r-s); padding: 8px 10px; white-space: pre-wrap; }
  .drafts { display: grid; gap: 4px; max-height: 200px; overflow: auto; }
  .draft {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 10px;
    background: var(--surface);
    border: 1px solid var(--line);
    border-radius: var(--r-s);
    font: inherit;
    color: inherit;
    text-align: left;
    cursor: pointer;
    animation: mc-enter .3s var(--ease-out) both;
  }
  .draft:hover { border-color: var(--line-2); }
  .draft.on { border-color: var(--text-3); box-shadow: 0 0 0 2px var(--surface-4); }
  .draft .grow { display: grid; min-width: 0; }
  .draft strong { font-size: 12.5px; }
  .draft .muted { font-size: 11.5px; }
  .num { flex: none; display: grid; place-items: center; width: 20px; height: 20px; border-radius: 50%; background: var(--surface-4); font-size: 11px; font-weight: 700; }
  .draft.on .num { background: var(--text); color: var(--surface); }
  .again { align-self: flex-start; }
</style>
