<!--
  Último nodo del flujo: qué quedó en tu proyecto y un botón para verlo funcionando.
  · En revisión: la entrega del equipo, para probarla antes de decidir.
  · Aprobada: lo que se fusionó (rama, commit, archivos) y «Ver en el navegador»,
    que levanta el proyecto y abre la página en cuanto el servidor anuncia su URL.
-->
<script lang="ts">
  import { onMount } from "svelte";
  import { api, detail, errMsg, onPreview, onPreviewLine, type PreviewStatus, type Run, type Step } from "../lib/api";
  import Glyph from "../lib/Glyph.svelte";
  import Icon from "../lib/Icon.svelte";

  let {
    run,
    human,
    width,
    friendly = false,
    onopen,
  }: { run: Run; human: Step | null; width: number; friendly?: boolean; onopen: (tab: "summary" | "changes") => void } = $props();

  const approved = $derived(run.status === "aprobada");
  const m = $derived(human ? detail(human).merge : undefined);
  // En revisión se prueba la copia del equipo; aprobada, el proyecto ya actualizado.
  const key = $derived(approved ? run.projectId : run.id);

  // Resumen de cambios: del resultado de la fusión o del diffstat de la entrega.
  const stats = $derived.by(() => {
    if (m) return { files: m.files.length, added: m.added, deleted: m.deleted };
    const last = (run.diffStat || "").trim().split("\n").pop() ?? "";
    const n = (re: RegExp) => Number(re.exec(last)?.[1] ?? 0);
    const files = n(/(\d+) files? changed/);
    return files ? { files, added: n(/(\d+) insertions?/), deleted: n(/(\d+) deletions?/) } : null;
  });

  let st = $state<PreviewStatus | null>(null);
  let wantOpen = $state(false);
  let lastLine = $state("");
  let error = $state("");

  const active = $derived(st?.state === "starting" || st?.state === "running");
  // Corto cuando ya está en marcha: la dirección se ve justo encima.
  const label = $derived(
    st?.url && st.state === "running" ? "Abrir" : st?.state === "starting" ? "Arrancando…" : approved ? "Ver en el navegador" : "Probar esta versión"
  );

  onMount(() => {
    api.GetPreview(key).then((s) => (st = s)).catch(() => {});
    const off1 = onPreview((s) => {
      if (s.key !== key) return;
      st = s;
      if (s.url && wantOpen) {
        wantOpen = false;
        api.OpenURL(s.url).catch((e) => (error = errMsg(e)));
      }
      if (s.state === "failed") wantOpen = false;
    });
    const off2 = onPreviewLine((l) => {
      if (l.key === key) lastLine = l.text;
    });
    return () => {
      off1();
      off2();
    };
  });

  async function view() {
    error = "";
    if (st?.url && st.state === "running") {
      api.OpenURL(st.url).catch((e) => (error = errMsg(e)));
      return;
    }
    wantOpen = true;
    try {
      st = await api.StartPreview(run.projectId, approved ? "" : run.id);
      if (st.url && wantOpen) {
        wantOpen = false;
        await api.OpenURL(st.url);
      }
    } catch (e) {
      wantOpen = false;
      error = errMsg(e);
    }
  }

  async function stop() {
    await api.StopPreview(key);
    st = await api.GetPreview(key);
  }
</script>

<div class="result" class:approved style="width:{width}px">
  <div class="top">
    <Glyph kind="orb" phase={approved ? "done" : "validating"} size={26} badge={false} />
    <div class="grow">
      <span class="eyebrow">{approved ? "Resultado" : friendly ? "Listo para ver" : "Entrega lista"}</span>
      <strong>
        {#if approved}{friendly ? "Ya está en tu proyecto" : `Fusionado en ${m?.branch ?? "la rama base"}`}
        {:else}{friendly ? "Pruébalo antes de decidir" : "Pruébala antes de decidir"}{/if}
      </strong>
    </div>
  </div>

  {#if stats}
    <div class="facts">
      {#if approved && m?.commit && !friendly}<span class="mono">{m.commit.slice(0, 7)}</span>{/if}
      <span>{stats.files} archivo{stats.files === 1 ? "" : "s"}</span>
      {#if !friendly}<span class="mono add">+{stats.added}</span><span class="mono del">−{stats.deleted}</span>{/if}
    </div>
  {/if}

  {#if active || st?.state === "failed" || error}
    <p class="state ellipsis" class:bad={st?.state === "failed" || !!error} title={error || st?.error || lastLine}>
      {#if error}{error}
      {:else if st?.state === "failed"}No arrancó · {st.error}
      {:else if st?.url}En marcha · <span class="mono">{st.url}</span>
      {:else}Arrancando… {lastLine ? `· ${lastLine}` : ""}{/if}
    </p>
  {/if}

  <div class="actions">
    <button class="btn sm primary grow main" onclick={view} disabled={st?.state === "starting" && !st?.url} title={label}>
      <Icon name="play" size={13} />
      <span class="ellipsis">{label}</span>
    </button>
    {#if active}
      <button class="btn sm ghost" onclick={stop} title="Detener"><Icon name="stop" size={13} /></button>
    {/if}
    <button class="btn sm ghost" onclick={() => onopen("changes")}>{friendly ? "Qué cambió" : "Cambios"}</button>
  </div>
</div>

<style>
  .result {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 11px 12px 11px;
    background: var(--surface);
    border: 1px solid var(--line);
    border-radius: var(--r-l);
    box-shadow: var(--shadow);
    animation: mc-pop .45s var(--ease-spring) both;
  }
  .top { display: flex; align-items: center; gap: 9px; }
  .top .grow { display: grid; min-width: 0; }
  .top strong { font-family: var(--font-head); font-size: 13.5px; }
  .facts { display: flex; flex-wrap: wrap; gap: 6px; font-size: 11.5px; color: var(--text-2); }
  .facts span { background: var(--surface-3); border-radius: 5px; padding: 1px 7px; }
  .facts .add { color: var(--ok); }
  .facts .del { color: var(--bad); }
  .state { font-size: 11.5px; color: var(--text-2); }
  .state.bad { color: var(--bad); }
  .actions { display: flex; gap: 6px; align-items: center; }
  .actions .grow { justify-content: center; }
  /* El texto nunca se sale del botón: se recorta con «…» y los botones de al lado no se encogen. */
  .actions .main { overflow: hidden; }
  .actions .main :global(svg) { flex-shrink: 0; }
  .actions > :not(.main) { flex-shrink: 0; }
</style>
