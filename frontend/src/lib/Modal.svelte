<script lang="ts">
  import type { Snippet } from "svelte";
  import Icon from "./Icon.svelte";

  let { title, onclose, children, width = 560 }: { title: string; onclose: () => void; children: Snippet; width?: number } = $props();

  function key(e: KeyboardEvent) {
    if (e.key === "Escape") onclose();
  }
</script>

<svelte:window onkeydown={key} />

<div class="scrim" role="presentation" onclick={onclose}></div>
<div class="modal card" role="dialog" aria-modal="true" aria-label={title} style="width:min({width}px, 92vw)">
  <header>
    <h2>{title}</h2>
    <button class="icon-btn" onclick={onclose} aria-label="Cerrar"><Icon name="x" /></button>
  </header>
  {@render children()}
</div>

<style>
  .scrim { position: fixed; inset: 0; background: var(--scrim); backdrop-filter: blur(2px); z-index: 40; animation: mc-fade .2s ease; }
  .modal {
    position: fixed;
    top: 10vh;
    left: 50%;
    transform: translateX(-50%);
    max-height: 80vh;
    overflow: auto;
    padding: 20px 22px 22px;
    z-index: 41;
    box-shadow: var(--shadow-l);
    animation: enter .28s var(--ease-out);
  }
  @keyframes enter { from { opacity: 0; transform: translate(-50%, 10px) scale(.98); } }
  header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 14px; }
</style>
