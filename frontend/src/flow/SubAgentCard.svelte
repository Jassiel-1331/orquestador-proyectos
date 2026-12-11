<!--
  Tarjeta de un subagente: cuelga de la tarjeta del agente que lo lanzó.
  Mientras trabaja muestra sus últimas acciones; al terminar, lo que le
  devolvió al agente principal.
-->
<script lang="ts">
  import type { SubAgent } from "../lib/activity";
  import Glyph from "../lib/Glyph.svelte";

  let {
    sub,
    width,
    height,
    more = 0,
    friendly = false,
    onselect,
  }: { sub: SubAgent; width: number; height: number; more?: number; friendly?: boolean; onselect: () => void } = $props();

  const running = $derived(sub.status === "running");
  const phase = $derived(running ? "executing" : sub.status === "error" ? "returned" : "done");
  const feed = $derived(sub.feed.slice(-2));
  const tip = $derived(
    [sub.kind ? `${sub.kind} · ${sub.title}` : sub.title, sub.result ? `\nDevolvió:\n${sub.result}` : ""].join("")
  );
</script>

<button class="sub-card" class:running class:err={sub.status === "error"} style="width:{width}px;height:{height}px" title={tip} onclick={onselect}>
  <div class="top">
    <Glyph kind="sonar" {phase} size={20} badge={false} />
    <span class="title">{sub.title}</span>
    {#if more}<span class="more" title="{more} subagente{more === 1 ? '' : 's'} más">+{more}</span>{/if}
  </div>

  {#if !friendly}
    <div class="meta mono">{sub.kind || "subagente"} · {sub.tools} accion{sub.tools === 1 ? "" : "es"}</div>
  {/if}

  {#if running}
    <ol class="feed">
      {#each feed as f (f.id)}
        <li class:done={f.done} class:say={!f.tool}>
          <span class="tick"></span>
          <span class="ellipsis" class:mono={!friendly && !!f.tool}>{friendly ? f.friendly : f.text}</span>
        </li>
      {:else}
        <li class="say"><span class="tick"></span><span class="ellipsis">{friendly ? "Empezando…" : "Iniciando subagente…"}</span></li>
      {/each}
    </ol>
  {:else}
    <p class="ret">
      <span class="ret-label">{sub.status === "error" ? "✕ Falló" : friendly ? "↩ Le contó al agente" : "↩ Devolvió"}</span>
      {sub.result || (friendly ? "Terminó su parte." : "Terminó sin mensaje.")}
    </p>
  {/if}
</button>

<style>
  .sub-card {
    position: absolute;
    display: flex;
    flex-direction: column;
    gap: 4px;
    padding: 7px 9px 6px;
    text-align: left;
    font: inherit;
    color: var(--text);
    background: var(--surface-2);
    border: 1px solid var(--line);
    border-radius: var(--r-s);
    cursor: pointer;
    overflow: hidden;
    animation: mc-pop .4s var(--ease-spring) both;
    transition: background-color .3s, box-shadow .3s, transform .15s;
  }
  .sub-card:hover { transform: translateY(-1px); }
  /* Sin bordes de color: la fase la indica la figura animada. */
  .sub-card.running { background: var(--surface); box-shadow: var(--shadow-s); }

  .top { display: flex; align-items: flex-start; gap: 6px; min-width: 0; }
  .top :global(.glyph) { flex: none; }
  .title {
    flex: 1;
    min-width: 0;
    font-size: 11.5px;
    font-weight: 600;
    line-height: 1.3;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
  .more { flex: none; font-size: 10px; color: var(--text-3); }
  .meta { font-size: 10px; color: var(--text-3); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }

  .feed { flex: 1; list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; justify-content: flex-end; gap: 1px; overflow: hidden; }
  .feed li { display: flex; align-items: center; gap: 6px; height: 16px; font-size: 10.8px; color: var(--text); animation: feed-in .35s var(--ease-out) both; min-width: 0; }
  .feed li .mono { font-size: 10.2px; }
  .feed li.done { color: var(--text-3); }
  .feed li.say { color: var(--text-2); font-style: italic; }
  .tick { flex: none; width: 6px; height: 6px; border-radius: 50%; background: var(--ph-executing); box-shadow: 0 0 0 3px color-mix(in srgb, var(--ph-executing) 22%, transparent); animation: mc-breathe 1.2s ease-in-out infinite; }
  .feed li.done .tick { background: transparent; border: 1.5px solid var(--line-2); box-shadow: none; animation: none; }
  .feed li.say .tick { border-radius: 2px; background: var(--text-3); box-shadow: none; animation: none; }
  @keyframes feed-in { from { opacity: 0; transform: translateY(5px); } }

  .ret {
    flex: 1;
    margin: 0;
    font-size: 11px;
    line-height: 1.35;
    color: var(--text-2);
    display: -webkit-box;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
  .ret-label { font-weight: 700; color: var(--ok); margin-right: 3px; }
  .sub-card.err .ret-label { color: var(--bad); }
</style>
