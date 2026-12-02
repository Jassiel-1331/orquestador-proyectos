<script lang="ts">
  import { onMount, tick } from "svelte";
  import { api, onEvent, onChanged, errMsg, type MCEvent, type Run, type Task } from "./lib/api";
  import { runStatus, time, eventIcon } from "./lib/format";
  import Chip from "./lib/Chip.svelte";
  import Stepper from "./lib/Stepper.svelte";
  import DiffView from "./lib/DiffView.svelte";

  let { task, onchanged, ondeleted }: { task: Task; onchanged: () => void; ondeleted: () => void } = $props();

  let runs = $state<Run[]>([]);
  let runId = $state<string | null>(null);
  let events = $state<MCEvent[]>([]);
  let diff = $state<string | null>(null);
  let feedback = $state("");
  let error = $state("");
  let busy = $state(false);
  let showTools = $state(true);
  let logEl: HTMLElement | undefined = $state();

  const run = $derived(runs.find((r) => r.id === runId) ?? null);
  const running = $derived(run?.status === "ejecutando" || run?.status === "probando");
  const canStart = $derived(task.status === "pendiente" || task.status === "fallida");
  const visible = $derived(showTools ? events : events.filter((e) => !e.type.startsWith("tool.")));
  const limits = $derived([...events].reverse().find((e) => e.type === "agent.limits"));
  const lastTest = $derived([...events].reverse().find((e) => e.type === "test.finished"));

  async function loadRuns(selectLatest = false) {
    runs = await api.ListRuns(task.id);
    if ((selectLatest || !runId) && runs.length) runId = runs[0].id;
  }

  async function loadRun() {
    diff = null;
    events = runId ? await api.ListEvents(runId) : [];
    if (run?.status === "revision") loadDiff();
    scrollEnd();
  }

  async function loadDiff() {
    if (!runId) return;
    try {
      diff = await api.GetDiff(runId);
    } catch (e) {
      diff = null;
    }
  }

  async function scrollEnd() {
    await tick();
    if (logEl) logEl.scrollTop = logEl.scrollHeight;
  }

  onMount(() => {
    loadRuns().then(loadRun);
    const offE = onEvent((e) => {
      if (e.runId === runId) {
        events = [...events, e];
        scrollEnd();
      } else if (e.taskId === task.id) {
        loadRuns(true).then(loadRun);
      }
    });
    const offC = onChanged(async (c) => {
      if (c.taskId !== task.id) return;
      const prev = run?.status;
      await loadRuns();
      if (run && run.status === "revision" && prev !== "revision") loadDiff();
    });
    return () => { offE(); offC(); };
  });

  async function act(fn: () => Promise<unknown>, after?: () => Promise<void> | void) {
    busy = true;
    error = "";
    try {
      await fn();
      onchanged();
      await after?.();
    } catch (e) {
      error = errMsg(e);
    } finally {
      busy = false;
    }
  }

  const start = () => act(() => api.StartTask(task.id), async () => { await loadRuns(true); await loadRun(); });
  const cancel = () => act(() => api.CancelRun(runId!));
  const approve = () => act(() => api.ApproveRun(runId!), async () => { await loadRuns(); await loadRun(); });
  const discard = () => {
    if (confirm("¿Descartar los cambios de este intento? Se borra su worktree.")) act(() => api.DiscardRun(runId!), async () => { await loadRuns(); await loadRun(); });
  };
  const sendBack = () => act(() => api.ReturnRun(runId!, feedback), async () => { feedback = ""; await loadRuns(true); await loadRun(); });
  const remove = () => {
    if (confirm(`¿Borrar la tarea "${task.title}" y su historial?`)) act(() => api.DeleteTask(task.id), ondeleted);
  };

  function selectRun(id: string) {
    runId = id;
    loadRun();
  }
</script>

<div class="wrap">
  <div class="card info">
    <div class="row">
      <h2 class="grow">{task.title}</h2>
      {#if canStart}
        <button class="primary" disabled={busy} onclick={start}>{runs.length ? "Reintentar" : "Ejecutar con agente"}</button>
      {/if}
      {#if running}<button class="danger" disabled={busy} onclick={cancel}>Detener</button>{/if}
      {#if !running && task.status !== "revision"}<button class="ghost danger" onclick={remove} title="Borrar tarea">Borrar</button>{/if}
    </div>
    {#if task.goal}<p class="pre">{task.goal}</p>{/if}
    {#if task.acceptance}<div><h3>Criterios de aceptación</h3><p class="pre">{task.acceptance}</p></div>{/if}
  </div>

  {#if error}<p class="error">{error}</p>{/if}

  {#if run}
    {@const [label, tone] = runStatus(run.status)}
    <div class="card runcard">
      <div class="row">
        <Chip {label} {tone} />
        <span class="mono muted">intento {run.attempt} · {run.branch}</span>
        <span class="grow"></span>
        {#if run.turns}<span class="muted">{run.turns} turnos · ~US${run.costUsd.toFixed(2)} <span title="Estimación reportada por el CLI; no es tu saldo oficial">(est.)</span></span>{/if}
        {#if runs.length > 1}
          <select onchange={(e) => selectRun((e.target as HTMLSelectElement).value)} value={runId}>
            {#each runs as r}<option value={r.id}>Intento {r.attempt} · {runStatus(r.status)[0]}</option>{/each}
          </select>
        {/if}
      </div>

      <Stepper {run} />

      {#if run.error}<p class="error">{run.error}</p>{/if}
      {#if limits}<p class="muted small">{limits.summary}</p>{/if}
    </div>

    {#if run.status === "revision"}
      <div class="card review">
        <h2>Revisión de la entrega</h2>
        {#if run.diffStat}<pre class="mono stat">{run.diffStat}</pre>{/if}
        {#if lastTest}<p class="small">{lastTest.summary}</p>{/if}
        {#if diff !== null}<DiffView {diff} />{:else}<button onclick={loadDiff}>Ver diff</button>{/if}
        <div class="row actions">
          <button class="primary" disabled={busy} onclick={approve}>Aprobar y fusionar</button>
          <button disabled={busy} onclick={discard}>Descartar</button>
        </div>
        <label>Devolver al agente con comentarios
          <textarea bind:value={feedback} placeholder="Qué debe corregir…"></textarea>
        </label>
        <div><button disabled={busy || !feedback.trim()} onclick={sendBack}>Devolver</button></div>
      </div>
    {:else if (run.status === "fallida" || run.status === "cancelada" || run.status === "interrumpida")}
      <div class="row"><button disabled={busy} onclick={discard}>Descartar worktree de este intento</button></div>
    {/if}

    <div class="card">
      <div class="row loghead">
        <h3 class="grow">Actividad</h3>
        <label class="check"><input type="checkbox" bind:checked={showTools} /> herramientas</label>
      </div>
      <ol class="log" bind:this={logEl}>
        {#each visible as e (e.id)}
          <li class="ev {e.type.replaceAll('.', '-')}">
            <span class="t mono">{time(e.at)}</span>
            <span class="i">{eventIcon(e.type)}</span>
            <span class="s">{e.summary}</span>
            {#if e.type === "test.finished" && e.payload?.output}
              <details><summary>salida</summary><pre class="mono">{e.payload.output}</pre></details>
            {/if}
          </li>
        {:else}
          <li class="muted">Sin actividad todavía.</li>
        {/each}
      </ol>
    </div>
  {:else}
    <p class="muted">Esta tarea aún no se ha ejecutado. El agente trabajará en una copia aislada del repositorio; al terminar podrás revisar el diff y decidir.</p>
  {/if}
</div>

<style>
  .wrap { display: grid; gap: 14px; }
  .info, .runcard, .review { padding: 16px; display: grid; gap: 12px; }
  .pre { white-space: pre-wrap; margin: 4px 0 0; }
  .small { font-size: 12px; margin: 0; }
  .stat { margin: 0; padding: 10px 12px; background: #f5f5f4; border-radius: 8px; overflow: auto; }
  .actions { gap: 10px; }
  select { font: inherit; padding: 5px 8px; border-radius: 8px; border: 1px solid var(--line-strong); background: #fff; }
  .loghead { padding: 12px 16px 0; }
  .check { display: flex; flex-direction: row; gap: 6px; align-items: center; }
  .check input { width: auto; }
  .log { list-style: none; margin: 0; padding: 8px 16px 14px; max-height: 420px; overflow: auto; display: grid; gap: 2px; }
  .ev { display: grid; grid-template-columns: 68px 18px 1fr; gap: 6px; align-items: baseline; padding: 3px 0; border-bottom: 1px dashed #f0efee; }
  .ev .t { color: var(--muted); }
  .ev .i { text-align: center; color: var(--muted); }
  .ev details { grid-column: 3; }
  .ev pre { max-height: 240px; overflow: auto; background: #f5f5f4; padding: 8px; border-radius: 6px; white-space: pre-wrap; }
  .agent-message .s { color: var(--text); }
  [class*="tool-"] .s { color: var(--muted); font-size: 13px; }
  .run-failed .s, .run-interrupted .s { color: var(--bad); font-weight: 600; }
  .run-review .s, .run-approved .s { color: var(--ok); font-weight: 600; }
  .test-finished .s, .test-started .s { color: var(--warn); }
</style>
