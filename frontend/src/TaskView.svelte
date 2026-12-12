<!-- Vista de una tarea: cabecera, banda en vivo, lienzo del equipo e inspector. -->
<script lang="ts">
  import { onMount } from "svelte";
  import { api, errMsg, onChanged, onEvent, type MCEvent, type Project, type Run, type Step, type Task } from "./lib/api";
  import { buildActivity } from "./lib/activity";
  import { duration, usd } from "./lib/format";
  import Glyph from "./lib/Glyph.svelte";
  import Icon from "./lib/Icon.svelte";
  import PhaseDot from "./lib/PhaseDot.svelte";
  import { prefs } from "./lib/prefs.svelte";
  import Pulse from "./lib/Pulse.svelte";
  import { ROLES, roleName, runLabel, stepPhase, taskLabel, taskPhase, type RoleId } from "./lib/roles";
  import FlowCanvas from "./flow/FlowCanvas.svelte";
  import Inspector from "./flow/Inspector.svelte";

  let { project, taskId, onedit }: { project: Project; taskId: string; onedit: (t: Task) => void } = $props();

  let task = $state<Task | null>(null);
  let runs = $state<Run[]>([]);
  let runId = $state<string | null>(null);
  let steps = $state<Step[]>([]);
  // $state.raw: los eventos no se editan, solo se añaden; así Svelte no envuelve cada uno.
  let events = $state.raw<MCEvent[]>([]);
  let selectedId = $state<string | null>(null);
  let follow = $state(true); // seguir automáticamente al paso activo
  let error = $state("");
  let now = $state(Date.now());

  const run = $derived(runs.find((r) => r.id === runId) ?? null);
  const activity = $derived(buildActivity(events));
  const friendly = $derived(prefs.friendly);

  // Carriles visibles: los del equipo configurado + los que ya tienen pasos.
  const lanes = $derived.by<RoleId[]>(() => {
    const used = new Set(steps.map((s) => s.role));
    return (["plan", "implement", "test", "review", "human"] as RoleId[]).filter(
      (r) =>
        used.has(r) ||
        r === "implement" ||
        r === "human" ||
        (r === "plan" && project.usePlanner) ||
        (r === "review" && project.useReviewer) ||
        (r === "test" && !!project.testCommand)
    );
  });

  const current = $derived(
    [...steps].reverse().find((s) => s.status === "running" || s.status === "waiting") ?? null
  );
  const selected = $derived(steps.find((s) => s.id === selectedId) ?? null);

  // Ritmo de eventos de los últimos 10 s → amplitud de la onda de actividad.
  const rate = $derived.by(() => {
    const cutoff = now - 10_000;
    let n = 0;
    for (let i = events.length - 1; i >= 0 && n < 30; i--) {
      if (new Date(events[i].at).getTime() < cutoff) break;
      n++;
    }
    return Math.min(1, n / 12);
  });
  const lastAct = $derived(current ? activity.get(current.id) : undefined);

  async function loadTask() {
    try {
      const ts = (await api.ListTasks(project.id)) ?? [];
      task = ts.find((t) => t.id === taskId) ?? null;
      runs = (await api.ListRuns(taskId)) ?? [];
      if (!runId || !runs.some((r) => r.id === runId)) runId = runs[0]?.id ?? null;
    } catch (e) {
      error = errMsg(e);
    }
  }

  async function loadRun(id: string | null) {
    if (!id) {
      steps = [];
      events = [];
      return;
    }
    const [s, ev] = await Promise.all([api.ListSteps(id), api.ListEvents(id)]);
    if (id !== runId) return;
    steps = s ?? [];
    events = ev ?? [];
  }

  async function refreshSteps() {
    if (!runId) return;
    const id = runId;
    const s = await api.ListSteps(id);
    if (id === runId) steps = s ?? [];
  }

  $effect(() => {
    loadRun(runId);
  });

  // Sigue al paso activo mientras el usuario no elija otro.
  $effect(() => {
    if (follow) {
      const target = current ?? steps[steps.length - 1] ?? null;
      selectedId = target?.id ?? null;
    }
  });

  onMount(() => {
    loadTask();
    const t = setInterval(() => (now = Date.now()), 1000);
    // Los eventos llegan en ráfagas; se agrupan y la vista se recalcula como mucho una vez
    // por cuadro, para que las animaciones no se entrecorten.
    let pending: MCEvent[] = [];
    let frame = 0;
    const flush = () => {
      frame = 0;
      const batch = pending.filter((e) => e.runId === runId);
      pending = [];
      if (batch.length) events = events.concat(batch);
    };
    const offEv = onEvent((e) => {
      if (e.runId !== runId) return;
      pending.push(e);
      if (!frame) frame = requestAnimationFrame(flush);
    });
    const offCh = onChanged(async (c) => {
      if (c.taskId !== taskId) return;
      const prevLatest = runs[0]?.id;
      await loadTask();
      if (runs[0] && runs[0].id !== prevLatest) {
        runId = runs[0].id; // un intento nuevo empezó
        follow = true;
      } else {
        refreshSteps();
      }
    });
    return () => {
      clearInterval(t);
      if (frame) cancelAnimationFrame(frame);
      offEv();
      offCh();
    };
  });

  function select(id: string) {
    selectedId = id;
    follow = false;
    if (!prefs.inspectorOpen) prefs.setInspector(true);
  }

  // ---------- panel de detalles ----------
  const panelOpen = $derived(prefs.inspectorOpen);
  const pinned = $derived(prefs.inspectorPinned);
  const togglePanel = () => prefs.setInspector(!prefs.inspectorOpen);
  const togglePin = () => prefs.setInspector(true, !prefs.inspectorPinned);
  function onKey(e: KeyboardEvent) {
    if (e.key === "Escape" && panelOpen && !pinned && !(e.target as HTMLElement)?.closest?.("textarea,input")) prefs.setInspector(false);
  }
  const needsYou = $derived(run?.status === "revision");

  // Desde el nodo «Resultado»: muestra el paso final en el panel, en la pestaña pedida.
  let inspTab = $state<"summary" | "activity" | "changes">("summary");
  function openResult(tab: "summary" | "changes") {
    const h = [...steps].reverse().find((s) => s.role === "human");
    if (h) select(h.id);
    inspTab = tab;
    if (!prefs.inspectorOpen) prefs.setInspector(true);
  }

  async function start() {
    error = "";
    try {
      const r = await api.StartTask(taskId);
      runId = r.id;
      follow = true;
      await loadTask();
    } catch (e) {
      error = errMsg(e);
    }
  }

  const canStart = $derived(task && (task.status === "pendiente" || task.status === "fallida"));
</script>

<svelte:window onkeydown={onKey} />

{#if task}
  <div class="view">
    <!-- cabecera de una línea: tarea, estado, lo que pasa ahora y acciones -->
    <header class="top">
      <div class="title">
        <PhaseDot phase={taskPhase(task.status)} size={18} />
        <h1 class="ellipsis" title={task.goal ? `${task.title}\n\n${task.goal}` : task.title}>{task.title}</h1>
        <span class="pill phase ph-{taskPhase(task.status)}">{taskLabel(task.status, friendly)}</span>
        {#if task.reference}
          <span class="ref" title={`Documento de referencia del equipo:\n${task.reference}`}><Icon name="file" size={12} /><span class="ellipsis">{task.reference.split(/[\\/]/).pop()}</span></span>
        {/if}
      </div>

      {#if run && current}
        <div class="now ph-{stepPhase(current)}">
          <Glyph kind={ROLES[current.role as RoleId]?.glyph ?? "orb"} phase={stepPhase(current)} size={22} badge={false} />
          <strong>{roleName(current.role, friendly)}</strong>
          <span class="ellipsis grow">
            {#if current.status === "waiting"}
              {friendly ? "El equipo terminó. Te toca revisar." : "Entrega lista · esperando tu decisión"}
            {:else if lastAct?.lastAt}
              {friendly ? lastAct.lastFriendly : lastAct.lastText}
            {:else}
              {friendly ? "Preparándose…" : "Iniciando agente…"}
            {/if}
          </span>
          {#if current.status === "running"}<Pulse amp={rate} width={70} height={18} />{/if}
          {#if !friendly}<span class="stat mono">{duration(run.startedAt, undefined, now)} · {usd(run.costUsd)}</span>{/if}
        </div>
      {:else if run}
        <div class="now still ph-{run.status === 'aprobada' ? 'done' : run.status === 'fallida' ? 'returned' : 'queued'}">
          <span class="ellipsis grow" title={run.error || ""}>
            {#if run.status === "aprobada"}✓ {friendly ? "Cambios aplicados a tu proyecto" : `Fusionado en ${project.baseBranch}`}
            {:else if run.status === "fallida"}{friendly ? "El equipo no pudo terminar" : `Falló: ${run.error}`}
            {:else}{runLabel(run.status)}{/if}
          </span>
          {#if !friendly}<span class="stat mono">{usd(run.costUsd)}</span>{/if}
        </div>
      {:else}
        <span class="grow"></span>
      {/if}

      <div class="actions">
        {#if runs.length > 1}
          <select bind:value={runId} onchange={() => (follow = true)} aria-label="Intento">
            {#each runs as r}<option value={r.id}>Intento {r.attempt} · {runLabel(r.status)}</option>{/each}
          </select>
        {/if}
        {#if task.status === "pendiente" || task.status === "fallida"}
          <button class="btn ghost" onclick={() => task && onedit(task)}><Icon name="edit" /> Editar</button>
        {/if}
        {#if canStart}
          <button class="btn primary" onclick={start}><Icon name="play" /> {task.status === "fallida" ? "Reintentar" : "Iniciar"}</button>
        {/if}
        <button class="btn ghost icon" class:on={panelOpen} onclick={togglePanel} title={panelOpen ? "Plegar detalles" : "Mostrar detalles"} aria-label="Panel de detalles">
          <Icon name="panel" />
        </button>
      </div>
    </header>

    {#if error}<p class="error-box" style="margin:0 16px 8px">{error}</p>{/if}

    <div class="work" class:pinned={panelOpen && pinned}>
      <div class="canvas-wrap">
        <FlowCanvas {steps} {lanes} {activity} {selectedId} {friendly} onselect={select} {run} onopen={openResult} />
        <div class="floaters">
          {#if !follow && current}
            <button class="btn sm" onclick={() => (follow = true)}>Seguir al equipo</button>
          {/if}
          {#if needsYou && !panelOpen}
            <button class="btn sm primary" onclick={() => prefs.setInspector(true)}>{friendly ? "Te toca decidir" : "Revisar y decidir"}</button>
          {/if}
        </div>
      </div>

      {#if panelOpen}
        <div class="side" class:floating={!pinned}>
          <Inspector
            {run}
            step={selected}
            {events}
            {friendly}
            {now}
            {pinned}
            bind:tab={inspTab}
            onpin={togglePin}
            onclose={() => prefs.setInspector(false)}
            onapprove={async () => { if (run) { await api.ApproveRun(run.id); await loadTask(); } }}
            onreturn={async (f) => { if (run) { await api.ReturnRun(run.id, f); follow = true; await loadTask(); } }}
            ondiscard={async () => { if (run) { await api.DiscardRun(run.id); await loadTask(); } }}
            oncancel={async () => { if (run) await api.CancelRun(run.id); }}
            onretry={start}
          />
        </div>
      {:else}
        <button class="rail" onclick={() => prefs.setInspector(true)} title="Mostrar detalles">
          <Icon name="panel" size={15} />
          <span>{friendly ? "Qué pasa" : "Detalles"}</span>
          {#if needsYou}<span class="dot" aria-label="Te toca decidir"></span>{/if}
        </button>
      {/if}
    </div>
  </div>
{/if}

<style>
  .view { display: flex; flex-direction: column; height: 100%; min-height: 0; }

  .top { display: flex; align-items: center; gap: 12px; padding: 10px 16px; min-height: 56px; }
  .title { display: flex; align-items: center; gap: 9px; min-width: 0; flex: 0 1 auto; max-width: 48%; }
  .title h1 { font-size: 16.5px; min-width: 0; }
  .title .pill { flex: none; }
  .ref { display: inline-flex; align-items: center; gap: 4px; flex: 0 1 auto; min-width: 0; max-width: 170px; font-size: 11px; color: var(--text-2); background: var(--surface-3); border-radius: 999px; padding: 2px 8px; }

  .now {
    flex: 1 1 0;
    min-width: 0;
    display: flex;
    align-items: center;
    gap: 9px;
    height: 36px;
    padding: 0 12px;
    border-radius: 999px;
    background: color-mix(in srgb, var(--pc) 8%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--pc) 18%, var(--line));
    font-size: 12.5px;
    animation: mc-enter .35s var(--ease-out);
  }
  .now strong { color: var(--pc); font-family: var(--font-head); flex: none; }
  .now .grow { color: var(--text-2); min-width: 0; }
  .now.still .grow { color: var(--pc); font-weight: 600; }
  .stat { font-size: 11px; color: var(--text-3); flex: none; }

  .actions { display: flex; gap: 6px; align-items: center; flex: none; }
  .actions select { width: auto; height: 32px; padding: 0 8px; }
  .btn.icon { width: 32px; padding: 0; justify-content: center; }
  .btn.icon.on { background: var(--surface-3); color: var(--text); }

  .work { position: relative; flex: 1; min-height: 0; display: grid; grid-template-columns: minmax(0, 1fr) auto; }
  .work.pinned { grid-template-columns: minmax(0, 1fr) 360px; }
  .canvas-wrap { position: relative; min-width: 0; min-height: 0; display: flex; flex-direction: column; }
  .canvas-wrap > :global(.canvas) { flex: 1; }
  .floaters { position: absolute; right: 16px; bottom: 16px; z-index: 6; display: flex; gap: 8px; }
  .floaters .btn { box-shadow: var(--shadow); }

  .side { min-height: 0; min-width: 0; }
  .side.floating {
    position: absolute;
    top: 8px;
    right: 0;
    bottom: 8px;
    width: min(380px, 92%);
    z-index: 8;
    animation: panel-in .28s var(--ease-out);
  }
  @keyframes panel-in { from { transform: translateX(24px); opacity: 0; } }

  .rail {
    position: relative;
    width: 34px;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
    padding: 14px 0;
    border: 0;
    border-left: 1px solid var(--line);
    border-top: 1px solid var(--line);
    background: var(--surface);
    color: var(--text-3);
    font: inherit;
    font-size: 11.5px;
    font-weight: 600;
    cursor: pointer;
  }
  .rail:hover { color: var(--text); background: var(--surface-2); }
  .rail span:not(.dot) { writing-mode: vertical-rl; letter-spacing: .04em; }
  .rail .dot { width: 8px; height: 8px; border-radius: 50%; background: var(--primary); animation: mc-breathe 1.4s ease-in-out infinite; }
</style>
