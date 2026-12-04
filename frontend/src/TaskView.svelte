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
  let events = $state<MCEvent[]>([]);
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
    const offEv = onEvent((e) => {
      if (e.runId === runId) events = [...events, e];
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
      offEv();
      offCh();
    };
  });

  function select(id: string) {
    selectedId = id;
    follow = false;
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

{#if task}
  <div class="view">
    <header class="top">
      <div class="title">
        <span class="eyebrow">{project.name}</span>
        <div class="row">
          <h1 class="ellipsis">{task.title}</h1>
          <span class="pill phase ph-{taskPhase(task.status)}">
            <PhaseDot phase={taskPhase(task.status)} size={12} />
            {taskLabel(task.status, friendly)}
          </span>
        </div>
        {#if task.goal}<p class="goal ellipsis" title={task.goal}>{task.goal}</p>{/if}
        {#if task.reference}
          <span class="ref" title={task.reference}><Icon name="file" size={12} /> {task.reference.split(/[\\/]/).pop()}<span class="muted"> · referencia del equipo</span></span>
        {/if}
      </div>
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
      </div>
    </header>

    {#if error}<p class="error-box" style="margin:0 20px 10px">{error}</p>{/if}

    <!-- banda en vivo: quién trabaja y qué hace ahora -->
    {#if run && current}
      <div class="live ph-{stepPhase(current)}">
        <Glyph kind={ROLES[current.role as RoleId]?.glyph ?? "orb"} phase={stepPhase(current)} size={28} badge={false} />
        <div class="grow live-text">
          <strong>{roleName(current.role, friendly)}</strong>
          <span class="ellipsis">
            {#if current.status === "waiting"}
              {friendly ? "El equipo terminó. Te toca revisar." : "Entrega lista · esperando tu decisión"}
            {:else if lastAct?.lastAt}
              {friendly ? lastAct.lastFriendly : lastAct.lastText}
            {:else}
              {friendly ? "Preparándose…" : "Iniciando agente…"}
            {/if}
          </span>
        </div>
        {#if current.status === "running"}
          <Pulse amp={rate} width={140} height={26} />
        {/if}
        {#if !friendly}
          <span class="stat mono">{duration(run.startedAt, undefined, now)}</span>
          <span class="stat mono">{usd(run.costUsd)}</span>
        {/if}
      </div>
    {:else if run}
      <div class="live ph-{run.status === 'aprobada' ? 'done' : run.status === 'fallida' ? 'returned' : 'queued'} still">
        <span class="grow">
          {#if run.status === "aprobada"}✓ {friendly ? "Cambios aplicados a tu proyecto." : `Fusionado en ${project.baseBranch}.`}
          {:else if run.status === "fallida"}{friendly ? "El equipo no pudo terminar. Mira qué pasó y vuelve a intentarlo." : `Falló: ${run.error}`}
          {:else}{runLabel(run.status)}{/if}
        </span>
        {#if !friendly}<span class="stat mono">{usd(run.costUsd)}</span>{/if}
      </div>
    {/if}

    <div class="work">
      <div class="canvas-wrap">
        <FlowCanvas {steps} {lanes} {activity} {selectedId} {friendly} onselect={select} />
        {#if !follow && current}
          <button class="btn sm follow" onclick={() => (follow = true)}>Seguir al equipo</button>
        {/if}
      </div>
      <Inspector
        {run}
        step={selected}
        {events}
        {friendly}
        {now}
        onapprove={async () => { if (run) { await api.ApproveRun(run.id); await loadTask(); } }}
        onreturn={async (f) => { if (run) { await api.ReturnRun(run.id, f); follow = true; await loadTask(); } }}
        ondiscard={async () => { if (run) { await api.DiscardRun(run.id); await loadTask(); } }}
        oncancel={async () => { if (run) await api.CancelRun(run.id); }}
        onretry={start}
      />
    </div>
  </div>
{/if}

<style>
  .view { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  .top { display: flex; align-items: flex-start; gap: 16px; padding: 18px 20px 12px; }
  .title { flex: 1; min-width: 0; display: grid; gap: 3px; }
  .title h1 { font-size: 20px; }
  .goal { color: var(--text-2); font-size: 12.5px; max-width: 760px; }
  .ref { display: inline-flex; align-items: center; gap: 5px; justify-self: start; font-size: 11.5px; color: var(--text-2); background: var(--surface-3); border-radius: 999px; padding: 2px 9px; margin-top: 2px; }
  .actions { display: flex; gap: 8px; align-items: center; }
  .actions select { width: auto; height: 32px; padding: 0 8px; }

  .live {
    margin: 0 20px 12px;
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 8px 14px;
    border-radius: var(--r-l);
    background: color-mix(in srgb, var(--pc) 7%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--pc) 22%, var(--line));
    animation: mc-enter .35s var(--ease-out);
    min-height: 46px;
  }
  .live.still { color: var(--pc); font-weight: 600; font-size: 12.5px; }
  .live-text { display: flex; gap: 8px; align-items: baseline; min-width: 0; }
  .live-text strong { color: var(--pc); font-family: var(--font-head); flex: none; }
  .live-text span { color: var(--text-2); font-size: 12.5px; }
  .stat { font-size: 11px; color: var(--text-3); flex: none; }

  .work { flex: 1; min-height: 0; display: grid; grid-template-columns: 1fr 340px; }
  .canvas-wrap { position: relative; min-width: 0; min-height: 0; display: flex; flex-direction: column; }
  .canvas-wrap > :global(.canvas) { flex: 1; }
  .follow { position: absolute; right: 16px; bottom: 16px; z-index: 5; box-shadow: var(--shadow); }
</style>
