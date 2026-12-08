<!--
  Levantar el proyecto y verlo funcionar. Sin runId usa el repositorio principal;
  con runId, la copia de trabajo de esa ejecución (probar antes de aprobar).
-->
<script lang="ts">
  import { onMount, tick } from "svelte";
  import { api, errMsg, onPreview, onPreviewLine, type PreviewStatus } from "./api";
  import Icon from "./Icon.svelte";
  import PhaseDot from "./PhaseDot.svelte";
  import type { Phase } from "./roles";

  let {
    projectId,
    runId = "",
    friendly = false,
    compact = false,
  }: { projectId: string; runId?: string; friendly?: boolean; compact?: boolean } = $props();

  const key = $derived(runId || projectId);
  let st = $state<PreviewStatus | null>(null);
  let error = $state("");
  let busy = $state(false);
  let showLog = $state(false);
  let logEl = $state<HTMLPreElement>();

  const active = $derived(st?.state === "starting" || st?.state === "running");
  const PHASE: Record<string, Phase> = { starting: "analyzing", running: "executing", failed: "returned", stopped: "queued" };
  const label = $derived.by(() => {
    switch (st?.state) {
      case "starting":
        return friendly ? "Arrancando…" : "Arrancando (instalando y compilando)…";
      case "running":
        return st.url ? (friendly ? "Funcionando" : "En marcha") : "En marcha (sin dirección web)";
      case "failed":
        return friendly ? "No pudo arrancar" : "Se detuvo con error";
      default:
        return friendly ? "Apagado" : "Detenido";
    }
  });

  async function load() {
    try {
      st = await api.GetPreview(key);
    } catch (e) {
      error = errMsg(e);
    }
  }

  async function scrollLog() {
    await tick();
    if (logEl) logEl.scrollTop = logEl.scrollHeight;
  }

  onMount(() => {
    load();
    const off1 = onPreview((s) => {
      if (s.key !== key) return;
      st = s;
      if (s.state === "failed") showLog = true;
      scrollLog();
    });
    const off2 = onPreviewLine((l) => {
      if (l.key !== key || !st) return;
      st.lines = [...(st.lines ?? []), l.text].slice(-300);
      scrollLog();
    });
    return () => {
      off1();
      off2();
    };
  });

  async function start() {
    busy = true;
    error = "";
    try {
      st = await api.StartPreview(projectId, runId);
    } catch (e) {
      error = errMsg(e);
      await load();
      showLog = true;
    } finally {
      busy = false;
    }
  }

  async function stop() {
    busy = true;
    try {
      await api.StopPreview(key);
      await load();
    } finally {
      busy = false;
    }
  }

  async function open() {
    if (!st?.url) return;
    try {
      await api.OpenURL(st.url);
    } catch (e) {
      error = errMsg(e);
    }
  }
</script>

<div class="rp" class:compact>
  <div class="head">
    <PhaseDot phase={PHASE[st?.state ?? "stopped"] ?? "queued"} size={16} />
    <span class="grow state">{label}</span>
    {#if active}
      <button class="btn sm" disabled={busy} onclick={stop}><Icon name="stop" size={13} /> Detener</button>
    {:else}
      <button class="btn sm primary" disabled={busy} onclick={start}>
        <Icon name="play" size={13} /> {runId ? (friendly ? "Probarlo" : "Probar esta versión") : friendly ? "Encender" : "Levantar"}
      </button>
    {/if}
  </div>

  {#if st?.url && active}
    <button class="url" onclick={open} title="Abrir en el navegador">
      <span class="mono ellipsis">{st.url}</span>
      <span class="go">Abrir ↗</span>
    </button>
  {/if}

  {#if !friendly && st?.command && st.state !== "stopped"}
    <code class="cmd ellipsis" title={st.command}>{st.command}</code>
  {/if}

  {#if error}<p class="error-box">{error}</p>{:else if st?.state === "failed" && st.error}<p class="error-box">{st.error}</p>{/if}

  {#if (st?.lines?.length ?? 0) > 0}
    <button class="link" onclick={() => { showLog = !showLog; scrollLog(); }}>
      {showLog ? "Ocultar salida" : `Ver salida (${st?.lines?.length ?? 0} líneas)`}
    </button>
    {#if showLog}<pre class="logbox out" bind:this={logEl}>{(st?.lines ?? []).join("\n")}</pre>{/if}
  {/if}
</div>

<style>
  .rp { display: flex; flex-direction: column; gap: 8px; min-width: 0; }
  .head { display: flex; align-items: center; gap: 8px; }
  .state { font-size: 12.5px; font-weight: 600; color: var(--text-2); }
  .url {
    display: flex;
    align-items: center;
    gap: 8px;
    font: inherit;
    font-size: 12px;
    color: var(--text);
    background: var(--surface-2);
    border: 1px solid var(--line);
    border-radius: var(--r-s);
    padding: 6px 9px;
    cursor: pointer;
    text-align: left;
    min-width: 0;
  }
  .url:hover { border-color: var(--line-2); }
  .url .mono { flex: 1; min-width: 0; }
  .go { flex: none; font-weight: 600; color: var(--primary); }
  .cmd { font-family: var(--font-mono); font-size: 11px; color: var(--text-3); display: block; }
  .link { align-self: flex-start; font: inherit; font-size: 11.5px; color: var(--text-3); background: none; border: 0; padding: 0; cursor: pointer; text-decoration: underline; }
  .link:hover { color: var(--text); }
  .out { max-height: 200px; overflow: auto; margin: 0; font-size: 10.5px; white-space: pre-wrap; word-break: break-word; }
  .compact .out { max-height: 140px; }
</style>
