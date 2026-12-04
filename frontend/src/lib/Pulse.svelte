<!-- Onda de actividad: su amplitud sigue el ritmo real de eventos del agente. -->
<script lang="ts">
  let { amp = 0.3, running = true, width = 120, height = 28 }: { amp?: number; running?: boolean; width?: number; height?: number } = $props();

  // 4 periodos en 200 unidades; la animación desliza 100 (2 periodos) → bucle sin saltos.
  const d = $derived.by(() => {
    const a = 3 + Math.max(0, Math.min(1, amp)) * 15;
    let s = "";
    for (let x = 0; x <= 200; x += 2) {
      const y = 20 - Math.sin((x / 50) * Math.PI * 2) * a;
      s += (x === 0 ? "M" : "L") + x + " " + y.toFixed(2);
    }
    return s;
  });
</script>

<span class="pulse" class:running style="width:{width}px;height:{height}px" aria-hidden="true">
  <svg viewBox="0 0 100 40" preserveAspectRatio="none">
    <g class="wave"><path {d} fill="none" stroke="currentColor" stroke-width="2.2" vector-effect="non-scaling-stroke" stroke-linejoin="round" /></g>
  </svg>
</span>

<style>
  .pulse { display: inline-block; color: var(--pc, var(--accent)); overflow: hidden; flex: none; mask-image: linear-gradient(90deg, transparent, black 18%, black 82%, transparent); }
  svg { width: 100%; height: 100%; overflow: visible; }
  path { transition: d .6s ease; }
  .wave { animation: mc-slide 1.8s linear infinite; animation-play-state: paused; }
  .running .wave { animation-play-state: running; }
</style>
