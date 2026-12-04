<!-- Portada de un proyecto: el equipo configurado y las tareas agrupadas por estado. -->
<script lang="ts">
  import type { Project, Task } from "./lib/api";
  import { ago } from "./lib/format";
  import Glyph from "./lib/Glyph.svelte";
  import Icon from "./lib/Icon.svelte";
  import PhaseDot from "./lib/PhaseDot.svelte";
  import { prefs } from "./lib/prefs.svelte";
  import { ROLES, roleName, taskLabel, taskPhase, type RoleId } from "./lib/roles";

  let {
    project,
    tasks,
    onopen,
    oncreate,
    onsettings,
  }: { project: Project; tasks: Task[]; onopen: (id: string) => void; oncreate: () => void; onsettings: () => void } = $props();

  const friendly = $derived(prefs.friendly);

  const team = $derived<RoleId[]>(
    (["plan", "implement", "test", "review", "human"] as RoleId[]).filter(
      (r) => (r !== "plan" || project.usePlanner) && (r !== "review" || project.useReviewer) && (r !== "test" || !!project.testCommand)
    )
  );

  const GROUPS: { key: string; label: string; friendly: string; statuses: string[] }[] = [
    { key: "attention", label: "Necesitan tu atención", friendly: "Te toca a ti", statuses: ["revision", "fallida"] },
    { key: "running", label: "En curso", friendly: "El equipo trabaja en", statuses: ["ejecutando"] },
    { key: "pending", label: "Pendientes", friendly: "Por empezar", statuses: ["pendiente"] },
    { key: "done", label: "Entregadas", friendly: "Terminadas", statuses: ["completada"] },
  ];
  const grouped = $derived(GROUPS.map((g) => ({ ...g, items: tasks.filter((t) => g.statuses.includes(t.status)) })).filter((g) => g.items.length));
</script>

<div class="home">
  <header>
    <div class="grow">
      <span class="eyebrow">Proyecto</span>
      <h1>{project.name}</h1>
      {#if !friendly}
        <div class="meta row">
          <span class="mono ellipsis"><Icon name="folder" size={13} /> {project.repoPath}</span>
          <span class="mono"><Icon name="branch" size={13} /> {project.baseBranch}</span>
          {#if project.model}<span class="mono">modelo: {project.model}</span>{/if}
        </div>
      {/if}
    </div>
    <button class="btn ghost" onclick={onsettings}><Icon name="settings" /> Ajustes</button>
    <button class="btn primary" onclick={oncreate}><Icon name="plus" /> Nueva tarea</button>
  </header>

  <section class="team card">
    {#each team as r, i (r)}
      {#if i > 0}<span class="link" aria-hidden="true"></span>{/if}
      <div class="member">
        <Glyph kind={ROLES[r].glyph} phase="done" size={38} badge={false} />
        <strong>{roleName(r, friendly)}</strong>
        <span>{friendly ? ROLES[r].friendlyDesc : ROLES[r].desc}</span>
      </div>
    {/each}
  </section>
  {#if !friendly}
    <p class="hint">Hasta {project.maxFixes} correcci{project.maxFixes === 1 ? "ón automática" : "ones automáticas"} antes de pedirte ayuda. Cada tarea trabaja en su propio worktree.</p>
  {/if}

  {#if tasks.length === 0}
    <div class="empty card">
      <Glyph kind="orb" phase="queued" size={72} />
      <h2>{friendly ? "¿Qué quieres que haga el equipo?" : "Sin tareas todavía"}</h2>
      <p class="soft">Describe un cambio y el equipo lo planifica, programa, prueba y revisa. Tú solo decides al final.</p>
      <button class="btn primary" onclick={oncreate}><Icon name="plus" /> Crear la primera tarea</button>
    </div>
  {:else}
    {#each grouped as g (g.key)}
      <section class="group">
        <h3>{friendly ? g.friendly : g.label} <span class="muted">{g.items.length}</span></h3>
        <div class="list">
          {#each g.items as t (t.id)}
            <button class="task ph-{taskPhase(t.status)}" onclick={() => onopen(t.id)}>
              <PhaseDot phase={taskPhase(t.status)} size={18} />
              <span class="grow">
                <strong class="ellipsis">{t.title}</strong>
                {#if t.goal}<span class="ellipsis soft">{t.goal}</span>{/if}
              </span>
              <span class="pill phase">{taskLabel(t.status, friendly)}</span>
              <span class="when muted">{ago(t.updatedAt)}</span>
            </button>
          {/each}
        </div>
      </section>
    {/each}
  {/if}
</div>

<style>
  .home { padding: 22px 28px 40px; max-width: 1100px; display: flex; flex-direction: column; gap: 14px; }
  header { display: flex; align-items: flex-end; gap: 10px; }
  header h1 { font-size: 24px; }
  .meta { gap: 16px; color: var(--text-3); font-size: 11.5px; margin-top: 4px; }
  .meta span { display: inline-flex; gap: 5px; align-items: center; }

  .team { display: flex; align-items: stretch; padding: 16px 18px; gap: 0; overflow-x: auto; }
  .member { display: grid; justify-items: start; gap: 6px; min-width: 130px; flex: 1; }
  .member strong { font-family: var(--font-head); font-size: 13px; }
  .member span { font-size: 11.5px; color: var(--text-3); line-height: 1.35; padding-right: 10px; }
  .link { flex: 0 0 28px; align-self: center; height: 2px; margin: 0 6px 40px; background: repeating-linear-gradient(90deg, var(--line-2) 0 5px, transparent 5px 9px); }

  .group { display: grid; gap: 8px; margin-top: 8px; }
  .group h3 { font-size: 13px; color: var(--text-2); }
  .list { display: grid; gap: 6px; }
  .task {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 11px 14px;
    background: var(--surface);
    border: 1px solid var(--line);
    border-radius: var(--r);
    font: inherit;
    color: inherit;
    text-align: left;
    cursor: pointer;
    transition: border-color .15s, transform .15s, box-shadow .15s;
    animation: mc-enter .35s var(--ease-out) both;
  }
  .task:hover { border-color: color-mix(in srgb, var(--pc) 45%, var(--line)); box-shadow: var(--shadow); transform: translateY(-1px); }
  .task .grow { display: grid; gap: 1px; }
  .task strong { font-weight: 600; }
  .task .soft { font-size: 12px; }
  .when { font-size: 11.5px; width: 92px; text-align: right; flex: none; }

  .empty { display: grid; justify-items: center; text-align: center; gap: 10px; padding: 40px 20px; margin-top: 10px; }
  .empty p { max-width: 420px; }
</style>
