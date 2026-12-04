<!--
  Figura animada de un agente. La forma dice QUIÉN es (rol) y el movimiento
  dice QUÉ ESTÁ HACIENDO (fase), siguiendo la biblioteca de animaciones:
  en cola respira · analizando orbita lento · ejecutando gira rápido y fluye ·
  validando oscila · devuelto se sacude · completado se asienta.
-->
<script lang="ts">
  import type { GlyphKind, Phase } from "./roles";

  let {
    kind,
    phase = "queued",
    size = 44,
    idle = false,
    badge = true,
    progress = 0,
  }: {
    kind: GlyphKind;
    phase?: Phase;
    size?: number;
    idle?: boolean;
    badge?: boolean;
    progress?: number;
  } = $props();

  const active = $derived(!idle && (phase === "analyzing" || phase === "executing" || phase === "validating"));
  const speed = $derived(phase === "executing" ? 1 : phase === "analyzing" ? 3.2 : 2);
  const mark = $derived(!badge || idle ? "" : phase === "returned" ? "!" : phase === "done" ? "ok" : "");

  const RING = Array.from({ length: 24 }, (_, i) => {
    const a = (i / 24) * Math.PI * 2 - Math.PI / 2;
    return { x: 50 + Math.cos(a) * 38, y: 50 + Math.sin(a) * 38, i };
  });
  const lit = $derived(phase === "done" ? 24 : Math.round(Math.max(0, Math.min(1, progress)) * 24));

  const ORB_SYM: Record<Phase, string> = {
    queued: "…", analyzing: "{ }", executing: "</>", validating: "≈", returned: "!", done: "✓",
  };

  const PATH = "M12 80 C 30 24, 62 18, 84 38";
  const SAT = [[50, 15], [85, 50], [50, 85], [15, 50]];
</script>

<span
  class="glyph ph-{phase}"
  class:idle
  class:active
  style="--size:{size}px; --spd:{speed}"
  role="img"
  aria-label={phase}
>
  {#if kind === "orb"}
    <span class="orb">
      {#if active}<span class="orb-ring"></span>{/if}
      <span class="orb-blob"></span>
      <span class="orb-sym">{ORB_SYM[phase]}</span>
    </span>
  {:else}
    <svg viewBox="0 0 100 100" aria-hidden="true">
      {#if kind === "constellation"}
        {#if active}<circle class="halo" cx="50" cy="50" r="13" fill="currentColor" />{/if}
        <g class="spin" style="transform-origin:50px 50px">
          {#each SAT as [x, y], i}
            <line x1="50" y1="50" x2={x} y2={y} class="spoke" class:flow={active} stroke="currentColor" stroke-width="2.6" stroke-linecap="round" />
            <circle cx={x} cy={y} r="6.5" fill="currentColor" class="blink" style="animation-delay:{i * 0.35}s" />
          {/each}
        </g>
        <circle cx="50" cy="50" r="10.5" fill="currentColor" />
      {:else if kind === "gears"}
        <g class="spin" style="transform-origin:40px 58px">
          <circle cx="40" cy="58" r="25" fill="none" stroke="currentColor" stroke-width="9" stroke-dasharray="6.5 6.59" />
          <circle cx="40" cy="58" r="19" fill="none" stroke="currentColor" stroke-width="6" />
          <circle cx="40" cy="58" r="6" fill="currentColor" />
        </g>
        <g class="spin rev" style="transform-origin:74px 28px">
          <circle cx="74" cy="28" r="14" fill="none" stroke="currentColor" stroke-width="7" stroke-dasharray="5.5 5.5" />
          <circle cx="74" cy="28" r="9" fill="none" stroke="currentColor" stroke-width="4.5" />
          <circle cx="74" cy="28" r="3.5" fill="currentColor" />
        </g>
      {:else if kind === "ring"}
        {#each RING as d}
          <circle
            cx={d.x}
            cy={d.y}
            r="3.6"
            fill="currentColor"
            class="dot"
            class:on={d.i < lit}
            class:chase={active && d.i >= lit}
            style="animation-delay:{(d.i / 24) * 1.4}s"
          />
        {/each}
        {#if active}
          <circle class="spin" style="transform-origin:50px 50px" cx="50" cy="50" r="38" fill="none" stroke="currentColor" stroke-width="2.5" stroke-dasharray="26 213" stroke-linecap="round" opacity=".6" />
        {/if}
        <circle cx="50" cy="50" r="10" fill="currentColor" />
      {:else if kind === "radar"}
        <circle cx="50" cy="50" r="42" fill="none" stroke="currentColor" stroke-width="2.2" opacity=".4" />
        <circle cx="50" cy="50" r="27" fill="none" stroke="currentColor" stroke-width="1.6" opacity=".25" />
        <path d="M50 8V92M8 50H92" stroke="currentColor" stroke-width="1.2" opacity=".18" />
        <g class="spin" style="transform-origin:50px 50px">
          <path d="M50 50 L50 8 A42 42 0 0 1 86.4 29 Z" fill="currentColor" opacity=".26" />
          <line x1="50" y1="50" x2="86.4" y2="29" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" />
        </g>
        <circle cx="70" cy="66" r="3.6" fill="currentColor" class="blink" />
        <circle cx="30" cy="34" r="3" fill="currentColor" class="blink" style="animation-delay:.6s" />
        <circle cx="28" cy="70" r="2.6" fill="currentColor" class="blink" style="animation-delay:1.1s" />
        <path d="M50 38l10 4v7c0 7-4.5 11.5-10 13.5C44.5 60.5 40 56 40 49v-7z" fill="currentColor" />
      {:else if kind === "trajectory"}
        <path d={PATH} fill="none" stroke="currentColor" stroke-width="2.6" stroke-dasharray="4 5" class:flow={active} opacity=".5" />
        <circle cx="12" cy="80" r="4.5" fill="currentColor" opacity=".5" />
        <circle cx="84" cy="38" r="12" fill="none" stroke="currentColor" stroke-width="2.6" />
        <circle cx="84" cy="38" r="4.5" fill="currentColor" />
        {#if active}
          <path d="M-8 -6.5 L9 0 L-8 6.5 L-4 0 Z" fill="currentColor">
            <animateMotion dur="{phase === 'validating' ? 3.2 : 1.5}s" repeatCount="indefinite" rotate="auto" path={PATH} />
          </path>
        {:else if phase === "done"}
          <path d="M-8 -6.5 L9 0 L-8 6.5 L-4 0 Z" fill="currentColor" transform="translate(74 33) rotate(28)" />
        {:else}
          <path d="M-8 -6.5 L9 0 L-8 6.5 L-4 0 Z" fill="currentColor" transform="translate(16 70) rotate(-68)" />
        {/if}
      {:else if kind === "sonar"}
        {#if active}
          {#each [0, 0.8, 1.6] as delay}
            <circle class="ripple" style="animation-delay:{delay}s" cx="50" cy="50" r="42" fill="none" stroke="currentColor" stroke-width="2.4" />
          {/each}
          {#each [[-30, -22], [28, -26], [26, 30], [-28, 26]] as [dx, dy], i}
            <circle class="conv" style="--dx:{dx}px; --dy:{dy}px; animation-delay:{i * 0.5}s" cx="50" cy="50" r="3.5" fill="currentColor" />
          {/each}
        {:else}
          <circle cx="50" cy="50" r="22" fill="none" stroke="currentColor" stroke-width="2.4" opacity=".45" />
          <circle cx="50" cy="50" r="38" fill="none" stroke="currentColor" stroke-width="2" opacity=".2" />
        {/if}
        <circle cx="50" cy="50" r="8" fill="currentColor" />
      {/if}
    </svg>
  {/if}

  {#if mark}
    <span class="badge" class:bad={mark === "!"}>
      {#if mark === "!"}!{:else}
        <svg viewBox="0 0 12 12"><path d="M2.5 6.3l2.3 2.2 4.7-5" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
      {/if}
    </span>
  {/if}
</span>

<style>
  .glyph {
    position: relative;
    display: inline-grid;
    place-items: center;
    width: var(--size);
    height: var(--size);
    flex: none;
    color: var(--pc);
    transition: color .35s ease, opacity .35s ease;
  }
  .glyph > svg { width: 100%; height: 100%; overflow: visible; }
  .glyph.idle { --pc: var(--text-3); opacity: .5; }

  /* piezas que giran: solo se mueven en fases activas */
  .spin { transform-box: view-box; animation: mc-spin calc(var(--spd) * 2.6s) linear infinite; animation-play-state: paused; }
  .spin.rev { animation-name: mc-spinr; animation-duration: calc(var(--spd) * 1.5s); }
  .active .spin { animation-play-state: running; }

  .spoke { opacity: .45; }
  .flow { stroke-dasharray: 3 4; animation: mc-dash 1s linear infinite; }
  .blink { animation: none; }
  .active .blink { animation: mc-blink calc(var(--spd) * 1.2s) ease-in-out infinite; }
  .halo { transform-box: view-box; transform-origin: 50px 50px; animation: mc-pulse calc(var(--spd) * 1.6s) ease-out infinite; }

  .dot { opacity: .18; transition: opacity .3s; }
  .dot.on { opacity: 1; }
  .dot.chase { animation: mc-blink 1.4s ease-in-out infinite; }

  .ripple { transform-box: view-box; transform-origin: 50px 50px; animation: mc-ripple 2.4s ease-out infinite; opacity: 0; }
  .conv { animation: mc-converge 2s ease-in infinite; opacity: 0; }

  /* movimiento de la figura completa según la fase */
  .ph-queued:not(.idle) > svg, .ph-queued:not(.idle) > .orb { animation: mc-breathe 2.8s ease-in-out infinite; }
  .ph-validating:not(.idle) > svg { animation: mc-sway 2.8s ease-in-out infinite; }
  .ph-returned:not(.idle) > svg, .ph-returned:not(.idle) > .orb { animation: mc-shake .45s ease-in-out 2; }
  .ph-done:not(.idle) > svg, .ph-done:not(.idle) > .orb { animation: mc-pop .55s var(--ease-spring) both; }

  /* orbe líquido (proyecto / orquestador) */
  .orb { position: relative; width: 100%; height: 100%; display: grid; place-items: center; }
  .orb-blob {
    position: absolute;
    inset: 8%;
    background: radial-gradient(circle at 32% 28%, color-mix(in srgb, var(--pc) 45%, white), var(--pc) 70%);
    animation: mc-morph 7s ease-in-out infinite;
    box-shadow: inset 0 -4px 10px color-mix(in srgb, black 18%, transparent);
  }
  .active .orb-blob { animation-duration: 2.6s; }
  .idle .orb-blob { animation: none; border-radius: 50%; }
  .orb-ring { position: absolute; inset: 0; border-radius: 50%; border: 2px solid var(--pc); animation: mc-ripple 2.2s ease-out infinite; }
  .orb-sym { position: relative; color: white; font-family: var(--font-mono); font-weight: 700; font-size: calc(var(--size) * .26); letter-spacing: -.04em; }

  .badge {
    position: absolute;
    top: -6%;
    right: -8%;
    width: max(13px, calc(var(--size) * .32));
    height: max(13px, calc(var(--size) * .32));
    border-radius: 50%;
    display: grid;
    place-items: center;
    background: var(--ph-done);
    color: white;
    font-weight: 800;
    font-size: max(9px, calc(var(--size) * .2));
    line-height: 1;
    box-shadow: 0 0 0 2px var(--surface);
    animation: mc-pop .45s var(--ease-spring) both;
  }
  .badge.bad { background: var(--ph-returned); }
  .badge svg { width: 72%; height: 72%; }
</style>
