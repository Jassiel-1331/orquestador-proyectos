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
  import SubAgentCard from "./SubAgentCard.svelte";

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
  // Subagentes: tarjetas bajo la del agente que los lanzó, en una franja extra del carril.
  const SUB_W = 196;
  const SUB_H = 114;
  const SUB_SP = 10; // separación horizontal entre subagentes
  const SUB_GAP = 34; // espacio vertical para las conexiones
  const SUB_BAND = SUB_GAP + SUB_H + 12;
  const MAX_SUBS = 3;

  const laneIndex = $derived(new Map(lanes.map((l, i) => [l, i])));
  const subsOf = (s: Step) => activity.get(s.id)?.subs ?? [];

  // Carriles con algún paso que lanzó subagentes: necesitan la franja extra.
  const withSubs = $derived(new Set(steps.filter((s) => subsOf(s).length).map((s) => s.role as RoleId)));

  let availH = $state(0);
  // Alto base de carril: reparte el alto visible dentro de un rango cómodo.
  const LANE_H = $derived.by(() => {
    if (availH <= 0) return 176;
    const free = availH - 2 - withSubs.size * SUB_BAND;
    return Math.max(150, Math.min(240, Math.floor(free / Math.max(1, lanes.length))));
  });
  const laneH = $derived(lanes.map((l) => LANE_H + (withSubs.has(l) ? SUB_BAND : 0)));
  const laneTop = $derived(laneH.map((_, i) => laneH.slice(0, i).reduce((a, b) => a + b, 0)));

  // Ancho que ocupa un paso: su tarjeta o, si es más ancha, la fila de sus subagentes.
  const spanOf = (n: number) => (n <= 1 ? CARD_W : Math.max(CARD_W, n * SUB_W + (n - 1) * SUB_SP));

  // span: ancho del paso; la siguiente columna empieza después de sus subagentes.
  type Placed = { s: Step; x: number; y: number; h: number; span: number; subs: SubAgent[]; hidden: number; subY: number };
  const placed = $derived.by<Placed[]>(() => {
    let x = PAD;
    return steps
      .filter((s) => laneIndex.has(s.role as RoleId))
      .map((s) => {
        const all = subsOf(s);
        const subs = all.slice(-MAX_SUBS);
        const span = spanOf(subs.length);
        const room = LANE_H - 22;
        const h = Math.max(88, s.status === "running" ? room : Math.min(126, room));
        const top = laneTop[laneIndex.get(s.role as RoleId)!] + (LANE_H - h) / 2;
        const p = { s, x, y: top, h, span, subs, hidden: all.length - subs.length, subY: top + h + SUB_GAP };
        x += span + (COL_W - CARD_W);
        return p;
      });
  });
  const endX = $derived(placed.length ? placed[placed.length - 1].x + placed[placed.length - 1].span + (COL_W - CARD_W) : PAD);

  // Nodo final «Resultado»: en el carril «Tú», tras el último paso, cuando hay algo que ver.
  const RES_W = 268;
  const RES_H = 150;
  const humanStep = $derived([...steps].reverse().find((s) => s.role === "human") ?? null);
  const result = $derived.by(() => {
    if (!run || !placed.length || (run.status !== "aprobada" && run.status !== "revision")) return null;
    const lane = laneIndex.get("human") ?? lanes.length - 1;
    return { x: endX, y: laneTop[lane] + Math.max(8, (LANE_H - RES_H) / 2) };
  });

  const trackW = $derived(Math.max(endX + (result ? RES_W : 0) + 40, 520));
  const height = $derived(laneH.reduce((a, b) => a + b, 0));

  // Rama en ángulo recto con esquinas redondeadas: baja, gira hacia el subagente y baja.
  function branch(sx: number, sy: number, ex: number, ey: number): string {
    const my = (sy + ey) / 2;
    const dx = ex - sx;
    if (Math.abs(dx) < 1) return `M${sx} ${sy} L${ex} ${ey}`;
    const r = Math.min(8, Math.abs(dx) / 2, (ey - sy) / 2);
    const s = Math.sign(dx);
    return `M${sx} ${sy} L${sx} ${my - r} Q${sx} ${my} ${sx + s * r} ${my} L${ex - s * r} ${my} Q${ex} ${my} ${ex} ${my + r} L${ex} ${ey}`;
  }

  // Un subagente solo va centrado bajo su agente; varios, en fila desde su borde izquierdo.
  function subX(p: { x: number }, i: number, n = 0): number {
    if (n === 1) return p.x + (CARD_W - SUB_W) / 2;
    return p.x + i * (SUB_W + SUB_SP);
  }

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

  // Traspaso de un paso al siguiente. Si el paso lanzó subagentes, la flecha
  // sigue recta a la altura de la tarjeta hasta rebasarlos y solo entonces gira,
  // para no cruzar por encima de ellos.
  function handoff(a: Placed, x2: number, y2: number) {
    const x1 = a.x + CARD_W, y1 = a.y + a.h / 2;
    const xs = a.x + a.span;
    const bend = Math.max(30, (x2 - xs) * 0.6);
    const straight = xs > x1 ? ` L${xs} ${y1}` : "";
    return { d: `M${x1} ${y1}${straight} C${xs + bend} ${y1}, ${x2 - bend} ${y2}, ${x2} ${y2}`, mx: (xs + x2) / 2, my: (y1 + y2) / 2 };
  }

  type Link = { d: string; kind: "fwd" | "back" | "live"; mx: number; my: number; label: string };
  const links = $derived.by<Link[]>(() => {
    const out: Link[] = [];
    for (let i = 0; i + 1 < placed.length; i++) {
      const a = placed[i], b = placed[i + 1];
      const back = a.s.status === "returned";
      const live = b.s.status === "running" || b.s.status === "waiting";
      out.push({ ...handoff(a, b.x - 5, b.y + b.h / 2), kind: back ? "back" : live ? "live" : "fwd", label: decision(a.s) });
    }
    // Del último paso al resultado.
    if (result && placed.length) {
      const a = placed[placed.length - 1];
      out.push({
        ...handoff(a, result.x - 5, result.y + RES_H / 2),
        kind: run?.status === "aprobada" ? "fwd" : "live",
        label: run?.status === "aprobada" ? (friendly ? "aplicado" : "fusionado") : "",
      });
    }
    return out;
  });

  // Ramas hacia los subagentes: de la base de la tarjeta a cada uno. Mientras
  // trabaja, el encargo baja animado; al terminar, la flecha sube con lo que devolvió.
  type SubNode = { key: string; stepId: string; sub: SubAgent; x: number; y: number; path: string; more: number };
  const subNodes = $derived.by<SubNode[]>(() => {
    const out: SubNode[] = [];
    for (const p of placed) {
      const n = p.subs.length;
      if (!n) continue;
      p.subs.forEach((sub, i) => {
        const x = subX(p, i, n);
        // Árbol: un tronco baja del agente y se abre en una rama hacia cada subagente.
        const sx = p.x + CARD_W / 2, sy = p.y + p.h;
        const ex = x + SUB_W / 2, ey = p.subY - 2;
        out.push({ key: p.s.id + sub.id, stepId: p.s.id, sub, x, y: p.subY, path: branch(sx, sy, ex, ey), more: i === 0 ? p.hidden : 0 });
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
    const n = placed.length + subNodes.length + (result ? 1 : 0); // también cuando aparece un subagente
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
      {#each lanes as lane, i (lane)}
        {@const st = laneState.get(lane)}
        {@const live = st?.status === "running"}
        {@const act = st ? activity.get(st.id) : undefined}
        <div class="head ph-{st?.phase ?? 'queued'}" class:idle={!st} class:live style="height:{laneH[i]}px">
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
        <div class="lane-bg ph-{st?.phase ?? 'queued'}" class:live={st?.status === "running" || st?.status === "waiting"} style="top:{laneTop[i]}px;height:{laneH[i]}px"></div>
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
          {#if n.sub.status === "running"}
            <!-- el encargo baja al subagente mientras trabaja -->
            <path d={n.path} class="sublink running" />
            <circle r="2.6" class="sub-particle"><animateMotion dur="1.3s" repeatCount="indefinite" path={n.path} /></circle>
          {:else}
            <!-- al terminar, su respuesta sube al agente que lo lanzó -->
            <path d={n.path} class="sublink back" class:err={n.sub.status === "error"} marker-start="url(#mc-arrow-sub)" />
          {/if}
        {/each}
        <marker id="mc-arrow-sub" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
          <path d="M1 1L9 5L1 9z" class="arrow-sub" />
        </marker>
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
        <div class="sub-slot" style="left:{n.x}px;top:{n.y}px">
          <SubAgentCard sub={n.sub} width={SUB_W} height={SUB_H} more={n.more} {friendly} onselect={() => onselect(n.stepId)} />
        </div>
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
  .sublink { fill: none; stroke-width: 1.6; stroke-linecap: round; }
  .sublink.running { stroke: var(--ph-analyzing); stroke-dasharray: 3 4; animation: mc-dash .8s linear infinite; }
  .sublink.back { stroke: var(--text-3); }
  .sublink.back.err { stroke: var(--ph-returned); }
  .arrow-sub { fill: var(--text-3); }
  .sub-particle { fill: var(--ph-analyzing); }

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

  .sub-slot { position: absolute; z-index: 2; }
  .sub-slot :global(.sub-card) { left: 0; top: 0; }

  .result-slot { position: absolute; z-index: 3; }
  .empty { position: absolute; top: 50%; transform: translateY(-50%); color: var(--text-3); font-size: 13px; max-width: 420px; }
</style>
