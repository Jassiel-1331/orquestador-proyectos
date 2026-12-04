<!--
  Lienzo de carriles (swimlanes): una fila por rol del equipo y una columna por
  paso, en orden cronológico. Las conexiones muestran los traspasos: hacia
  adelante cuando el trabajo avanza, en rojo y curvas hacia atrás cuando alguien
  lo devuelve al programador.
-->
<script lang="ts">
  import type { Step } from "../lib/api";
  import type { StepActivity } from "../lib/activity";
  import Glyph from "../lib/Glyph.svelte";
  import { ROLES, roleName, stepLabel, stepPhase, type Phase, type RoleId } from "../lib/roles";
  import StepCard from "./StepCard.svelte";

  let {
    steps,
    lanes,
    activity,
    selectedId = null,
    friendly = false,
    onselect,
  }: {
    steps: Step[];
    lanes: RoleId[];
    activity: Map<string, StepActivity>;
    selectedId?: string | null;
    friendly?: boolean;
    onselect: (id: string) => void;
  } = $props();

  const HEAD_W = 156;
  const LANE_H = 104;
  const COL_W = 210;
  const CARD_W = 180;
  const CARD_H = 86;
  const PAD = 22;

  const laneIndex = $derived(new Map(lanes.map((l, i) => [l, i])));

  const placed = $derived(
    steps
      .filter((s) => laneIndex.has(s.role as RoleId))
      .map((s, col) => ({
        s,
        x: PAD + col * COL_W,
        y: laneIndex.get(s.role as RoleId)! * LANE_H + (LANE_H - CARD_H) / 2,
      }))
  );

  const trackW = $derived(Math.max(PAD + placed.length * COL_W + 60, 480));
  const height = $derived(lanes.length * LANE_H);

  type Link = { d: string; kind: "fwd" | "back" | "live"; mx: number; my: number; from: string };
  const links = $derived.by<Link[]>(() => {
    const out: Link[] = [];
    for (let i = 0; i + 1 < placed.length; i++) {
      const a = placed[i], b = placed[i + 1];
      const x1 = a.x + CARD_W, y1 = a.y + CARD_H / 2;
      const x2 = b.x - 4, y2 = b.y + CARD_H / 2;
      const back = a.s.status === "returned";
      const live = b.s.status === "running" || b.s.status === "waiting";
      const bend = Math.max(28, (x2 - x1) * 0.55);
      out.push({
        d: `M${x1} ${y1} C${x1 + bend} ${y1}, ${x2 - bend} ${y2}, ${x2} ${y2}`,
        kind: back ? "back" : live ? "live" : "fwd",
        mx: (x1 + x2) / 2,
        my: (y1 + y2) / 2,
        from: a.s.role,
      });
    }
    return out;
  });

  // Estado de cada carril: el del último paso de ese rol.
  const laneState = $derived.by(() => {
    const m = new Map<RoleId, { phase: Phase; status: string; count: number }>();
    for (const s of steps) {
      const prev = m.get(s.role as RoleId);
      m.set(s.role as RoleId, { phase: stepPhase(s), status: s.status, count: (prev?.count ?? 0) + 1 });
    }
    return m;
  });

  // Desplaza el lienzo hacia el paso más reciente cuando aparece uno nuevo.
  let scroller: HTMLDivElement | undefined = $state();
  let lastCount = 0;
  $effect(() => {
    const n = placed.length;
    if (scroller && n > lastCount) {
      const el = scroller;
      requestAnimationFrame(() => el.scrollTo({ left: el.scrollWidth, behavior: lastCount === 0 ? "auto" : "smooth" }));
    }
    lastCount = n;
  });
</script>

<div class="canvas dot-grid" bind:this={scroller}>
  <div class="inner" style="height:{height}px">
    <div class="heads" style="width:{HEAD_W}px">
      {#each lanes as lane (lane)}
        {@const st = laneState.get(lane)}
        <div class="head ph-{st?.phase ?? 'queued'}" class:idle={!st} style="height:{LANE_H}px">
          <Glyph kind={ROLES[lane].glyph} phase={st?.phase ?? "queued"} idle={!st} size={38} />
          <div class="head-text">
            <strong>{roleName(lane, friendly)}</strong>
            <span class="sub">
              {#if st}
                {stepLabel(st.status, friendly)}{#if st.count > 1 && !friendly} · ×{st.count}{/if}
              {:else}
                {friendly ? ROLES[lane].friendlyDesc : "Sin actividad"}
              {/if}
            </span>
          </div>
        </div>
      {/each}
    </div>

    <div class="track" style="width:{trackW}px">
      {#each lanes as lane, i (lane)}
        {@const st = laneState.get(lane)}
        <div class="lane-bg ph-{st?.phase ?? 'queued'}" class:live={st?.status === "running" || st?.status === "waiting"} style="top:{i * LANE_H}px;height:{LANE_H}px"></div>
      {/each}

      <svg class="links" width={trackW} height={height} aria-hidden="true">
        <defs>
          {#each ["fwd", "back", "live"] as k}
            <marker id="mc-arrow-{k}" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
              <path d="M1 1L9 5L1 9z" class="arrow-{k}" />
            </marker>
          {/each}
        </defs>
        {#each links as l, i (i)}
          <path d={l.d} class="link {l.kind}" marker-end="url(#mc-arrow-{l.kind})" />
        {/each}
      </svg>

      {#each links as l, i (i)}
        {#if l.kind === "back"}
          <span class="return-pill" style="left:{l.mx}px;top:{l.my}px">
            ↩ {friendly ? "a corregir" : `${roleName(l.from, false)} devuelve`}
          </span>
        {/if}
      {/each}

      {#each placed as p (p.s.id)}
        <div class="slot" style="left:{p.x}px;top:{p.y}px">
          <StepCard step={p.s} act={activity.get(p.s.id)} selected={selectedId === p.s.id} {friendly} onselect={() => onselect(p.s.id)} />
        </div>
      {/each}

      {#if placed.length === 0}
        <div class="empty" style="left:{PAD}px">
          {friendly ? "El equipo está listo. Pulsa «Iniciar» y míralo trabajar." : "Sin pasos todavía. Inicia la tarea para ver al equipo trabajar."}
        </div>
      {/if}
    </div>
  </div>
</div>

<style>
  .canvas { overflow: auto; min-height: 0; border-top: 1px solid var(--line); border-bottom: 1px solid var(--line); }
  .inner { display: flex; min-width: 100%; width: max-content; position: relative; }

  .heads { position: sticky; left: 0; z-index: 3; flex: none; background: color-mix(in srgb, var(--surface) 92%, transparent); backdrop-filter: blur(6px); border-right: 1px solid var(--line); }
  .head { display: flex; align-items: center; gap: 10px; padding: 0 12px; border-bottom: 1px solid var(--line); }
  .head:last-child { border-bottom: 0; }
  .head-text { display: grid; min-width: 0; }
  .head strong { font-family: var(--font-head); font-size: 13.5px; font-weight: 700; }
  .head .sub { font-size: 11.5px; color: var(--pc); line-height: 1.3; }
  .head.idle .sub { color: var(--text-3); }

  .track { position: relative; flex: 1 0 auto; }
  .lane-bg { position: absolute; left: 0; right: 0; border-bottom: 1px solid var(--line); transition: background-color .4s; }
  .lane-bg.live { background: color-mix(in srgb, var(--pc) 5%, transparent); }

  .links { position: absolute; inset: 0; overflow: visible; pointer-events: none; }
  .link { fill: none; stroke-width: 2; stroke-linecap: round; }
  .link.fwd { stroke: var(--line-2); }
  .link.live { stroke: var(--ph-executing); stroke-dasharray: 6 6; animation: mc-dash .9s linear infinite; }
  .link.back { stroke: var(--ph-returned); stroke-width: 2.2; stroke-dasharray: 7 5; animation: mc-dash 1.2s linear infinite; }
  .arrow-fwd { fill: var(--line-2); }
  .arrow-live { fill: var(--ph-executing); }
  .arrow-back { fill: var(--ph-returned); }

  .return-pill {
    position: absolute;
    transform: translate(-50%, -50%);
    z-index: 2;
    background: var(--bad-soft);
    color: var(--bad);
    border: 1px solid color-mix(in srgb, var(--bad) 30%, transparent);
    font-size: 10.5px;
    font-weight: 700;
    padding: 2px 8px;
    border-radius: 999px;
    white-space: nowrap;
    animation: mc-pop .4s var(--ease-spring) both;
  }

  .slot { position: absolute; width: 180px; height: 86px; z-index: 1; }
  .slot :global(.card-step) { left: 0; top: 0; }

  .empty { position: absolute; top: 50%; transform: translateY(-50%); color: var(--text-3); font-size: 13px; max-width: 420px; }
</style>
