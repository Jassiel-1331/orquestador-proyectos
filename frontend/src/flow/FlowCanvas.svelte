<!--
  Lienzo de carriles (swimlanes): una fila por rol del equipo y una columna por
  paso, en orden cronológico. Los carriles ocupan todo el alto disponible.
  - Las conexiones muestran los traspasos y llevan la decisión que viaja
    (plan, archivos, pruebas, veredicto); en rojo cuando alguien devuelve el trabajo.
  - Mientras un agente trabaja, su tarjeta muestra sus acciones en vivo y de ella
    cuelgan los subagentes que lanza, cada uno con su propio estado.
-->
<script lang="ts">
  import { detail, type Run, type Step } from "../lib/api";
  import type { StepActivity, SubAgent } from "../lib/activity";
  import Glyph from "../lib/Glyph.svelte";
  import { ROLES, roleName, stepLabel, stepPhase, type Phase, type RoleId } from "../lib/roles";
  import StepCard from "./StepCard.svelte";
  import ResultNode from "./ResultNode.svelte";

  let {
    steps,
    lanes,
    activity,
    selectedId = null,
    friendly = false,
    onselect,
    run = null,
    onopen = () => {},
  }: {
    run?: Run | null;
    onopen?: (tab: "summary" | "changes") => void;
    steps: Step[];
    lanes: RoleId[];
    activity: Map<string, StepActivity>;
    selectedId?: string | null;
    friendly?: boolean;
    onselect: (id: string) => void;
  } = $props();

  const HEAD_W = 188;
  const CARD_W = 240;
  const COL_W = 316; // tarjeta + espacio para la etiqueta del traspaso
  const PAD = 28;
  const SUB_H = 30;
  const SUB_GAP = 14;
  const MAX_SUBS = 3;

  let availH = $state(0);
  // Alto de carril: reparte el alto visible (sin scroll vertical) dentro de un rango cómodo.
  const LANE_H = $derived(availH > 0 ? Math.max(150, Math.min(240, Math.floor((availH - 2) / Math.max(1, lanes.length)))) : 176);

  const laneIndex = $derived(new Map(lanes.map((l, i) => [l, i])));

  type Placed = { s: Step; x: number; y: number; h: number; subs: SubAgent[]; hidden: number; subY: number };
  const placed = $derived.by<Placed[]>(() =>
    steps
      .filter((s) => laneIndex.has(s.role as RoleId))
      .map((s, col) => {
        const all = activity.get(s.id)?.subs ?? [];
        const subs = all.slice(-MAX_SUBS);
        const extra = subs.length ? SUB_GAP + SUB_H : 0;
        const room = LANE_H - 22 - extra;
        const h = Math.max(88, s.status === "running" ? room : Math.min(126, room));
        const top = laneIndex.get(s.role as RoleId)! * LANE_H + (LANE_H - h - extra) / 2;
        return { s, x: PAD + col * COL_W, y: top, h, subs, hidden: all.length - subs.length, subY: top + h + SUB_GAP };
      })
  );

  // Nodo final «Resultado»: en el carril «Tú», tras el último paso, cuando hay algo que ver.
  const RES_W = 268;
  const RES_H = 150;
  const humanStep = $derived([...steps].reverse().find((s) => s.role === "human") ?? null);
  const result = $derived.by(() => {
    if (!run || !placed.length || (run.status !== "aprobada" && run.status !== "revision")) return null;
    const lane = laneIndex.get("human") ?? lanes.length - 1;
    return { x: PAD + placed.length * COL_W, y: lane * LANE_H + Math.max(8, (LANE_H - RES_H) / 2) };
  });

  const trackW = $derived(Math.max(PAD + placed.length * COL_W + (result ? RES_W : 0) + 40, 520));
  const height = $derived(lanes.length * LANE_H);

  // Decisión que viaja de un paso al siguiente.
  function decision(s: Step): string {
    const d = detail(s);
    switch (s.role) {
      case "plan":
        return d.plan ? (friendly ? "plan listo" : `plan · ${d.plan.pasos.length} pasos`) : "";
      case "implement": {
        const n = d.files?.length ?? activity.get(s.id)?.files.length ?? 0;
        return n ? `${n} archivo${n === 1 ? "" : "s"}` : "";
      }
      case "test":
        return d.exitCode === undefined ? "" : d.exitCode === 0 ? "✓ pruebas ok" : "✕ fallan pruebas";
      case "review":
        return d.review ? (d.review.veredicto === "aprobado" ? "✓ aprobado" : `pide ${d.review.hallazgos?.length || ""} cambio${d.review.hallazgos?.length === 1 ? "" : "s"}`) : "";
      case "human":
        return s.status === "returned" ? "tu comentario" : "";
    }
    return "";
  }

  type Link = { d: string; kind: "fwd" | "back" | "live"; mx: number; my: number; label: string };
  const links = $derived.by<Link[]>(() => {
    const out: Link[] = [];
    for (let i = 0; i + 1 < placed.length; i++) {
      const a = placed[i], b = placed[i + 1];
      const x1 = a.x + CARD_W, y1 = a.y + a.h / 2;
      const x2 = b.x - 5, y2 = b.y + b.h / 2;
      const back = a.s.status === "returned";
      const live = b.s.status === "running" || b.s.status === "waiting";
      const bend = Math.max(30, (x2 - x1) * 0.6);
      out.push({
        d: `M${x1} ${y1} C${x1 + bend} ${y1}, ${x2 - bend} ${y2}, ${x2} ${y2}`,
        kind: back ? "back" : live ? "live" : "fwd",
        mx: (x1 + x2) / 2,
        my: (y1 + y2) / 2,
        label: decision(a.s),
      });
    }
    // Del último paso al resultado.
    if (result && placed.length) {
      const a = placed[placed.length - 1];
      const x1 = a.x + CARD_W, y1 = a.y + a.h / 2;
      const x2 = result.x - 5, y2 = result.y + RES_H / 2;
      const bend = Math.max(30, (x2 - x1) * 0.6);
      out.push({
        d: `M${x1} ${y1} C${x1 + bend} ${y1}, ${x2 - bend} ${y2}, ${x2} ${y2}`,
        kind: run?.status === "aprobada" ? "fwd" : "live",
        mx: (x1 + x2) / 2,
        my: (y1 + y2) / 2,
        label: run?.status === "aprobada" ? (friendly ? "aplicado" : "fusionado") : "",
      });
    }
    return out;
  });

  // Ramas hacia los subagentes: de la base de la tarjeta a cada nodo.
  type SubNode = { key: string; sub: SubAgent; x: number; y: number; w: number; path: string; more: number };
  const subNodes = $derived.by<SubNode[]>(() => {
    const out: SubNode[] = [];
    for (const p of placed) {
      const n = p.subs.length;
      if (!n) continue;
      const gap = 8;
      const w = (CARD_W - gap * (n - 1)) / n;
      p.subs.forEach((sub, i) => {
        const x = p.x + i * (w + gap);
        const sx = p.x + CARD_W / 2, sy = p.y + p.h;
        const ex = x + w / 2, ey = p.subY;
        out.push({
          key: p.s.id + sub.id,
          sub,
          x,
          y: p.subY,
          w,
          path: `M${sx} ${sy} C${sx} ${sy + SUB_GAP * 0.8}, ${ex} ${ey - SUB_GAP * 0.8}, ${ex} ${ey}`,
          more: i === 0 ? p.hidden : 0,
        });
      });
    }
    return out;
  });

  // Estado de cada carril: el del último paso de ese rol.
  const laneState = $derived.by(() => {
    const m = new Map<RoleId, { phase: Phase; status: string; count: number; id: string }>();
    for (const s of steps) {
      const prev = m.get(s.role as RoleId);
      m.set(s.role as RoleId, { phase: stepPhase(s), status: s.status, count: (prev?.count ?? 0) + 1, id: s.id });
    }
    return m;
  });

  // Desplaza el lienzo hacia el paso más reciente cuando aparece uno nuevo.
  let scroller: HTMLDivElement | undefined = $state();
  let lastCount = 0;
  $effect(() => {
    const n = placed.length + (result ? 1 : 0);
    if (scroller && n > lastCount) {
      const el = scroller;
      requestAnimationFrame(() => el.scrollTo({ left: el.scrollWidth, behavior: lastCount === 0 ? "auto" : "smooth" }));
    }
    lastCount = n;
  });
</script>

<div class="canvas dot-grid" bind:this={scroller} bind:clientHeight={availH}>
  <div class="inner" style="height:{height}px">
    <div class="heads" style="width:{HEAD_W}px">
      {#each lanes as lane (lane)}
        {@const st = laneState.get(lane)}
        {@const live = st?.status === "running"}
        {@const act = st ? activity.get(st.id) : undefined}
        <div class="head ph-{st?.phase ?? 'queued'}" class:idle={!st} class:live style="height:{LANE_H}px">
          <Glyph kind={ROLES[lane].glyph} phase={st?.phase ?? "queued"} idle={!st} size={46} />
          <div class="head-text">
            <strong>{roleName(lane, friendly)}</strong>
            <span class="sub">
              {#if st}
                {stepLabel(st.status, friendly)}{#if st.count > 1 && !friendly} · ×{st.count}{/if}
              {:else}
                {friendly ? ROLES[lane].friendlyDesc : "En espera"}
              {/if}
            </span>
            {#if live && act && act.subs.some((s) => s.status === "running")}
              <span class="subs-live">{act.subs.filter((s) => s.status === "running").length} subagente{act.subs.filter((s) => s.status === "running").length === 1 ? "" : "s"} activo{act.subs.filter((s) => s.status === "running").length === 1 ? "" : "s"}</span>
            {/if}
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
          {#if l.kind === "live"}
            <!-- el trabajo viajando hacia el agente activo -->
            <circle r="3.5" class="particle"><animateMotion dur="1.6s" repeatCount="indefinite" path={l.d} /></circle>
            <circle r="2.5" class="particle" opacity=".55"><animateMotion dur="1.6s" begin=".8s" repeatCount="indefinite" path={l.d} /></circle>
          {/if}
        {/each}
        {#each subNodes as n (n.key)}
          <path d={n.path} class="sublink" class:running={n.sub.status === "running"} />
        {/each}
      </svg>

      {#each links as l, i (i)}
        {#if l.kind === "back"}
          <span class="pill-dec back" style="left:{l.mx}px;top:{l.my}px">↩ {l.label.replace(/^[✓✕] /, "") || (friendly ? "a corregir" : "devuelto")}</span>
        {:else if l.label}
          <span class="pill-dec" style="left:{l.mx}px;top:{l.my}px">{l.label}</span>
        {/if}
      {/each}

      {#each placed as p (p.s.id)}
        <div class="slot" style="left:{p.x}px;top:{p.y}px;width:{CARD_W}px;height:{p.h}px">
          <StepCard step={p.s} act={activity.get(p.s.id)} width={CARD_W} height={p.h} selected={selectedId === p.s.id} {friendly} onselect={() => onselect(p.s.id)} />
        </div>
      {/each}

      {#each subNodes as n (n.key)}
        <button
          class="subnode"
          class:running={n.sub.status === "running"}
          class:err={n.sub.status === "error"}
          style="left:{n.x}px;top:{n.y}px;width:{n.w}px;height:{SUB_H}px"
          title={`${n.sub.kind ? n.sub.kind + " · " : ""}${n.sub.title}${n.sub.last ? "\n" + n.sub.last : ""}`}
          onclick={() => onselect(placed.find((p) => n.key.startsWith(p.s.id))!.s.id)}
        >
          <Glyph kind="sonar" phase={n.sub.status === "running" ? "executing" : n.sub.status === "error" ? "returned" : "done"} size={18} badge={false} />
          <span class="ellipsis grow">{n.sub.title}</span>
          {#if n.sub.status === "running" && !friendly && n.sub.tools}<span class="n mono">{n.sub.tools}</span>{/if}
          {#if n.sub.status === "done"}<span class="ok">✓</span>{/if}
          {#if n.more}<span class="more">+{n.more}</span>{/if}
        </button>
      {/each}

      {#if result && run}
        <div class="result-slot" style="left:{result.x}px;top:{result.y}px">
          {#key run.id}<ResultNode {run} human={humanStep} width={RES_W} {friendly} {onopen} />{/key}
        </div>
      {/if}

      {#if placed.length === 0}
        <div class="empty" style="left:{PAD}px">
          {friendly ? "El equipo está listo. Pulsa «Iniciar» y míralo trabajar." : "Sin pasos todavía. Inicia la tarea para ver al equipo trabajar."}
        </div>
      {/if}
    </div>
  </div>
</div>

<style>
  .canvas { overflow: auto; min-height: 0; border-top: 1px solid var(--line); }
  .inner { display: flex; min-width: 100%; width: max-content; position: relative; }

  .heads { position: sticky; left: 0; z-index: 4; flex: none; background: color-mix(in srgb, var(--surface) 94%, transparent); backdrop-filter: blur(6px); border-right: 1px solid var(--line); }
  .head { display: flex; align-items: center; gap: 12px; padding: 0 16px; border-bottom: 1px solid var(--line); }
  .head:last-child { border-bottom: 0; }
  .head-text { display: grid; min-width: 0; gap: 1px; }
  .head strong { font-family: var(--font-head); font-size: 14px; font-weight: 700; }
  .head .sub { font-size: 11.5px; color: var(--pc); line-height: 1.3; }
  .head.idle .sub { color: var(--text-3); }
  .head.idle :global(.glyph) { opacity: .7; }
  .subs-live { font-size: 10.5px; color: var(--ph-analyzing); animation: mc-fade .3s ease; }

  .track { position: relative; flex: 1 0 auto; }
  .lane-bg { position: absolute; left: 0; right: 0; border-bottom: 1px solid var(--line); transition: background-color .4s; }
  .lane-bg:last-of-type { border-bottom: 0; }
  .lane-bg.live { background: color-mix(in srgb, var(--pc) 5%, transparent); }

  .links { position: absolute; inset: 0; overflow: visible; pointer-events: none; z-index: 1; }
  .link { fill: none; stroke-width: 2; stroke-linecap: round; }
  .link.fwd { stroke: var(--line-2); }
  .link.live { stroke: var(--ph-executing); stroke-dasharray: 6 6; animation: mc-dash .9s linear infinite; }
  .link.back { stroke: var(--ph-returned); stroke-width: 2.2; stroke-dasharray: 7 5; animation: mc-dash 1.2s linear infinite; }
  .arrow-fwd { fill: var(--line-2); }
  .arrow-live { fill: var(--ph-executing); }
  .arrow-back { fill: var(--ph-returned); }
  .particle { fill: var(--ph-executing); }
  .sublink { fill: none; stroke: var(--line-2); stroke-width: 1.5; stroke-dasharray: 3 4; }
  .sublink.running { stroke: var(--ph-analyzing); animation: mc-dash .8s linear infinite; }

  .pill-dec {
    position: absolute;
    transform: translate(-50%, -50%);
    z-index: 3;
    background: var(--surface);
    color: var(--text-2);
    border: 1px solid var(--line);
    font-size: 10.5px;
    font-weight: 600;
    padding: 2px 8px;
    border-radius: 999px;
    white-space: nowrap;
    box-shadow: var(--shadow-s);
    animation: mc-pop .4s var(--ease-spring) both;
  }
  .pill-dec.back { background: var(--bad-soft); color: var(--bad); border-color: color-mix(in srgb, var(--bad) 30%, transparent); font-weight: 700; }

  .slot { position: absolute; z-index: 2; transition: top .35s var(--ease-out), height .35s var(--ease-out); }
  .slot :global(.card-step) { left: 0; top: 0; }

  .subnode {
    position: absolute;
    z-index: 2;
    display: flex;
    align-items: center;
    gap: 5px;
    padding: 0 8px 0 5px;
    font: inherit;
    font-size: 11px;
    color: var(--text-2);
    background: var(--surface-2);
    border: 1px solid var(--line);
    border-radius: 999px;
    cursor: pointer;
    min-width: 0;
    animation: mc-pop .4s var(--ease-spring) both;
    transition: color .3s, background-color .3s;
  }
  .subnode.running { color: var(--text); background: var(--surface); box-shadow: var(--shadow-s); }
  .subnode.err { color: var(--bad); }
  .subnode .grow { min-width: 0; }
  .subnode .n { font-size: 10px; color: var(--text-3); }
  .subnode .ok { color: var(--ok); font-weight: 700; font-size: 11px; }
  .subnode .more { font-size: 10px; color: var(--text-3); }

  .result-slot { position: absolute; z-index: 3; }
  .empty { position: absolute; top: 50%; transform: translateY(-50%); color: var(--text-3); font-size: 13px; max-width: 420px; }
</style>
