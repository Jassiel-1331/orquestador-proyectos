<!-- Indicador compacto de fase (18 px): anillo cuyo trazo crece con la fase. -->
<script lang="ts">
  import type { Phase } from "./roles";

  let { phase = "queued", size = 16 }: { phase?: Phase; size?: number } = $props();

  const DASH: Record<Phase, string> = {
    queued: "2 3.2",
    analyzing: "9 29",
    executing: "16 22",
    validating: "24 14",
    returned: "38 0",
    done: "38 0",
  };
</script>

<span class="pd ph-{phase}" style="--s:{size}px" aria-hidden="true">
  <svg viewBox="0 0 16 16">
    <circle cx="8" cy="8" r="6" fill="none" stroke="currentColor" stroke-width="2" opacity=".18" />
    <circle class="arc" cx="8" cy="8" r="6" fill="none" stroke="currentColor" stroke-width="2" stroke-dasharray={DASH[phase]} stroke-linecap="round" />
    {#if phase === "done"}
      <path d="M5.3 8.2l1.8 1.7 3.6-3.8" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" />
    {:else if phase === "returned"}
      <path d="M8 5v3.6M8 10.8v.2" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
    {/if}
  </svg>
</span>

<style>
  .pd { display: inline-grid; width: var(--s); height: var(--s); color: var(--pc); flex: none; }
  svg { width: 100%; height: 100%; overflow: visible; }
  .arc { transform-origin: 8px 8px; transform: rotate(-90deg); }
  .ph-queued svg { animation: mc-breathe 2.8s ease-in-out infinite; }
  .ph-analyzing .arc { animation: mc-spin 3s linear infinite; }
  .ph-executing .arc { animation: mc-spin 1s linear infinite; }
  .ph-validating svg { animation: mc-sway 2.6s ease-in-out infinite; }
  .ph-returned svg { animation: mc-shake .45s ease-in-out 2; }
  .ph-done svg { animation: mc-pop .5s var(--ease-spring) both; }
</style>
