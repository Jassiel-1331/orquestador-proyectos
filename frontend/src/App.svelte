<script lang="ts">
  import { onMount } from "svelte";
  import { api, onChanged, errMsg, type ProjectSummary } from "./lib/api";
  import Overview from "./Overview.svelte";
  import ProjectView from "./ProjectView.svelte";
  import ProjectForm from "./ProjectForm.svelte";

  let projects = $state<ProjectSummary[]>([]);
  let selected = $state<string | null>(null);
  let creating = $state(false);
  let claude = $state<{ found: boolean; version: string }>({ found: true, version: "" });
  let error = $state("");

  async function load() {
    try {
      projects = await api.ListProjects();
    } catch (e) {
      error = errMsg(e);
    }
  }

  onMount(() => {
    load();
    api.Status().then((s) => (claude = { found: s.claudeFound, version: s.claudeVersion }));
    return onChanged(() => load());
  });

  function needsAttention(p: ProjectSummary) {
    return (p.counts["revision"] ?? 0) + (p.counts["fallida"] ?? 0);
  }
</script>

<div class="shell">
  <aside>
    <button class="brand ghost" onclick={() => (selected = null)}>
      <span class="logo">◎</span> Mission Control
    </button>

    <nav>
      <h3>Proyectos</h3>
      {#each projects as p (p.id)}
        <button class="proj ghost" class:sel={selected === p.id} onclick={() => (selected = p.id)}>
          <span class="dot" class:run={(p.counts["ejecutando"] ?? 0) > 0}></span>
          <span class="grow ellipsis">{p.name}</span>
          {#if needsAttention(p)}<span class="badge">{needsAttention(p)}</span>{/if}
        </button>
      {:else}
        <p class="muted small">Aún no hay proyectos.</p>
      {/each}
      <button class="add" onclick={() => (creating = true)}>+ Nuevo proyecto</button>
    </nav>

    <footer class="small muted">
      {#if claude.found}
        Claude Code {claude.version.split(" ")[0]}
      {:else}
        <span class="warn">Claude Code no encontrado en el PATH</span>
      {/if}
    </footer>
  </aside>

  <main>
    {#if error}<p class="error">{error}</p>{/if}
    {#if selected}
      {#key selected}
        <ProjectView projectId={selected} ondeleted={() => { selected = null; load(); }} />
      {/key}
    {:else}
      <Overview {projects} onopen={(id) => (selected = id)} oncreate={() => (creating = true)} />
    {/if}
  </main>
</div>

{#if creating}
  <ProjectForm
    onclose={() => (creating = false)}
    oncreated={(id) => { creating = false; load(); selected = id; }}
  />
{/if}

<style>
  .shell { display: grid; grid-template-columns: 240px 1fr; height: 100%; }
  aside { border-right: 1px solid var(--line); background: #f5f5f4; display: flex; flex-direction: column; padding: 14px 10px; gap: 16px; min-height: 0; }
  .brand { font-weight: 700; font-size: 15px; text-align: left; display: flex; gap: 8px; align-items: center; }
  .logo { color: var(--accent); font-size: 18px; }
  nav { display: flex; flex-direction: column; gap: 2px; flex: 1; overflow: auto; }
  nav h3 { padding: 0 10px 6px; }
  .proj { display: flex; gap: 8px; align-items: center; text-align: left; padding: 7px 10px; }
  .proj.sel { background: #fff; border-color: var(--line); }
  .dot { width: 8px; height: 8px; border-radius: 50%; background: var(--line-strong); flex: none; }
  .dot.run { background: var(--accent); animation: pulse 1.4s ease-in-out infinite; }
  @keyframes pulse { 50% { opacity: .3; } }
  .badge { background: var(--violet-soft); color: var(--violet); font-size: 11px; font-weight: 700; border-radius: 999px; padding: 1px 7px; }
  .add { margin-top: 8px; }
  .small { font-size: 12px; padding: 0 10px; }
  .warn { color: var(--bad); }
  main { overflow: auto; min-width: 0; }
</style>
