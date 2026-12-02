<script lang="ts">
  import type { ProjectSummary } from "./lib/api";
  import { ago } from "./lib/format";
  import Chip from "./lib/Chip.svelte";

  let { projects, onopen, oncreate }: {
    projects: ProjectSummary[];
    onopen: (id: string) => void;
    oncreate: () => void;
  } = $props();

  const c = (p: ProjectSummary, k: string) => p.counts[k] ?? 0;
  const total = (k: string) => projects.reduce((n, p) => n + c(p, k), 0);
</script>

<div class="page">
  <header>
    <h1>Panel de proyectos</h1>
    <p class="muted">Estado real de cada proyecto, a partir de lo que han hecho sus agentes.</p>
  </header>

  <div class="stats">
    <div class="card stat"><b>{total("ejecutando")}</b><span>en curso</span></div>
    <div class="card stat"><b>{total("revision")}</b><span>esperan tu revisión</span></div>
    <div class="card stat"><b>{total("fallida")}</b><span>fallidas</span></div>
    <div class="card stat"><b>{total("completada")}</b><span>entregadas</span></div>
  </div>

  {#if projects.length === 0}
    <div class="card empty">
      <h2>Empieza registrando un repositorio</h2>
      <p class="muted">Mission Control trabaja sobre repositorios git locales. Cada tarea se ejecuta en una copia aislada (worktree) y nada llega a tu rama principal sin tu aprobación.</p>
      <button class="primary" onclick={oncreate}>+ Nuevo proyecto</button>
    </div>
  {:else}
    <div class="list">
      {#each projects as p (p.id)}
        <button class="card item" onclick={() => onopen(p.id)}>
          <div class="grow">
            <div class="row"><h2>{p.name}</h2><span class="mono muted">{p.baseBranch}</span></div>
            <div class="mono muted ellipsis">{p.repoPath}</div>
            {#if p.lastEvent}
              <div class="last ellipsis"><span class="muted">{ago(p.lastEvent.at)} ·</span> {p.lastEvent.summary}</div>
            {/if}
          </div>
          <div class="chips">
            {#if c(p, "ejecutando")}<Chip tone="info" label="{c(p, 'ejecutando')} en curso" />{/if}
            {#if c(p, "revision")}<Chip tone="violet" label="{c(p, 'revision')} para revisar" />{/if}
            {#if c(p, "fallida")}<Chip tone="bad" label="{c(p, 'fallida')} fallidas" />{/if}
            {#if c(p, "pendiente")}<Chip label="{c(p, 'pendiente')} pendientes" />{/if}
            {#if c(p, "completada")}<Chip tone="ok" label="{c(p, 'completada')} entregadas" />{/if}
          </div>
        </button>
      {/each}
    </div>
  {/if}
</div>

<style>
  .page { padding: 28px 32px; display: grid; gap: 20px; max-width: 1100px; }
  header { display: grid; gap: 4px; }
  .stats { display: grid; grid-template-columns: repeat(4, 1fr); gap: 12px; }
  .stat { padding: 14px 16px; display: grid; gap: 2px; }
  .stat b { font-size: 24px; }
  .stat span { color: var(--muted); font-size: 13px; }
  .empty { padding: 28px; display: grid; gap: 12px; justify-items: start; max-width: 620px; }
  .list { display: grid; gap: 10px; }
  .item { display: flex; gap: 16px; align-items: center; text-align: left; padding: 14px 16px; width: 100%; }
  .item:hover { border-color: var(--line-strong); }
  .item h2 { font-size: 15px; }
  .last { margin-top: 6px; font-size: 13px; }
  .chips { display: flex; flex-wrap: wrap; gap: 6px; justify-content: flex-end; max-width: 50%; }
</style>
