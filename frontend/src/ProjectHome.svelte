<!-- Portada de un proyecto: tareas en la columna principal; equipo y detalles al lado. -->
<script lang="ts">
  import type { Project, Task } from "./lib/api";
  import { ago } from "./lib/format";
  import Glyph from "./lib/Glyph.svelte";
  import Icon from "./lib/Icon.svelte";
  import PhaseDot from "./lib/PhaseDot.svelte";
  import { prefs } from "./lib/prefs.svelte";
  import { ROLES, roleName, taskLabel, taskPhase, type RoleId } from "./lib/roles";
  import RunPanel from "./lib/RunPanel.svelte";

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

  // "HEAD" como rama base suele venir de un repo sin rama activa: fusionar fallaría.
  const badBranch = $derived(!project.baseBranch || project.baseBranch === "HEAD");
</script>

<div class="home">
  <header>
    <div class="grow">
      <span class="eyebrow">Proyecto</span>
      <h1 class="ellipsis">{project.name}</h1>
    </div>
    <button class="btn ghost" onclick={onsettings}><Icon name="settings" /> Ajustes</button>
    <button class="btn primary" onclick={oncreate}><Icon name="plus" /> Nueva tarea</button>
  </header>

  <main class="tasks-col">
    {#if tasks.length === 0}
      <div class="empty card">
        <Glyph kind="constellation" phase="analyzing" size={88} badge={false} />
        <h2>{friendly ? "¿Qué quieres que haga el equipo?" : "Sin tareas todavía"}</h2>
        <p class="soft">Describe un cambio y el equipo lo planifica, programa, prueba y revisa en una copia aislada de tu repositorio. Tú solo decides al final.</p>
        <button class="btn primary big" onclick={oncreate}><Icon name="plus" /> Crear la primera tarea</button>
        <ol class="how">
          <li><strong>1</strong> Escribe qué necesitas y cómo saber que está bien.</li>
          <li><strong>2</strong> Mira al equipo trabajar en los carriles.</li>
          <li><strong>3</strong> Revisa el diff y aprueba, devuelve o descarta.</li>
        </ol>
      </div>
    {:else}
      {#each grouped as g (g.key)}
        <section class="group">
          <h3>{friendly ? g.friendly : g.label} <span class="muted">{g.items.length}</span></h3>
          <div class="list">
            {#each g.items as t (t.id)}
              <button class="task" onclick={() => onopen(t.id)}>
                <PhaseDot phase={taskPhase(t.status)} size={18} />
                <span class="grow">
                  <strong class="ellipsis">{t.title}</strong>
                  {#if t.goal}<span class="ellipsis soft">{t.goal}</span>{/if}
                </span>
                <span class="pill phase ph-{taskPhase(t.status)}">{taskLabel(t.status, friendly)}</span>
                <span class="when muted">{ago(t.updatedAt)}</span>
              </button>
            {/each}
          </div>
        </section>
      {/each}
    {/if}
  </main>

  <aside class="side">
    <section class="card run">
      <h3 class="eyebrow">{friendly ? "Ver tu proyecto" : "Levantar el proyecto"}</h3>
      {#key project.id}<RunPanel projectId={project.id} {friendly} />{/key}
    </section>

    <section class="card team">
      <h3 class="eyebrow">{friendly ? "Tu equipo" : "Equipo"}</h3>
      <ol>
        {#each team as r (r)}
          <li>
            <Glyph kind={ROLES[r].glyph} phase="done" size={32} badge={false} />
            <span class="grow">
              <strong>{roleName(r, friendly)}</strong>
              <span>{friendly ? ROLES[r].friendlyDesc : ROLES[r].desc}</span>
            </span>
          </li>
        {/each}
      </ol>
      <p class="hint">
        {project.maxFixes === 0
          ? "Sin correcciones automáticas: cualquier devolución te llega a ti."
          : `Hasta ${project.maxFixes} correcci${project.maxFixes === 1 ? "ón automática" : "ones automáticas"} antes de pedirte ayuda.`}
      </p>
    </section>

    {#if !friendly}
      <section class="card facts">
        <h3 class="eyebrow">Detalles</h3>
        <dl>
          <dt><Icon name="folder" size={13} /> Repositorio</dt>
          <dd class="mono selectable" title={project.repoPath}>{project.repoPath}</dd>
          <dt><Icon name="branch" size={13} /> Rama base</dt>
          <dd class="mono">{project.baseBranch || "—"}</dd>
          <dt><Icon name="terminal" size={13} /> Pruebas</dt>
          <dd class="mono">{project.testCommand || "sin comando (no hay carril de pruebas)"}</dd>
          <dt><Icon name="play" size={13} /> Levantar</dt>
          <dd class="mono">{project.runCommand || "detección automática"}</dd>
          <dt><Icon name="spark" size={13} /> Modelo</dt>
          <dd class="mono">{project.model || "el del CLI"}</dd>
        </dl>
        {#if badBranch}
          <p class="warn-box">La rama base es «{project.baseBranch || "vacía"}»: el repositorio no tenía una rama activa al registrarlo. Indica la rama real (p. ej. <code>main</code>) en Ajustes o no se podrá fusionar.</p>
        {/if}
        <button class="btn sm" onclick={onsettings}><Icon name="settings" size={14} /> Cambiar ajustes</button>
      </section>
    {/if}
  </aside>
</div>

<style>
  .home {
    min-height: 100%;
    max-width: 1560px;
    margin: 0 auto;
    padding: 26px 36px 36px;
    display: grid;
    grid-template-columns: minmax(0, 1fr) 320px;
    grid-template-rows: auto 1fr;
    gap: 22px 28px;
  }
  header { grid-column: 1 / -1; display: flex; align-items: flex-end; gap: 10px; }
  header h1 { font-size: 26px; }

  .tasks-col { display: flex; flex-direction: column; gap: 18px; min-width: 0; }

  .group { display: grid; gap: 8px; }
  .group h3 { font-size: 13px; color: var(--text-2); }
  .list { display: grid; gap: 6px; }
  .task {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 12px 14px;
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
  .task:hover { border-color: var(--line-2); box-shadow: var(--shadow); transform: translateY(-1px); }
  .task .grow { display: grid; gap: 1px; }
  .task strong { font-weight: 600; }
  .task .soft { font-size: 12px; }
  .when { font-size: 11.5px; width: 92px; text-align: right; flex: none; }

  .empty {
    flex: 1;
    min-height: 420px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    gap: 12px;
    padding: 40px 24px;
  }
  .empty h2 { font-size: 20px; margin-top: 6px; }
  .empty p { max-width: 460px; }
  .empty .big { height: 38px; padding: 0 16px; font-size: 14px; margin-top: 4px; }
  .how { list-style: none; margin: 22px 0 0; padding: 0; display: flex; gap: 12px; flex-wrap: wrap; justify-content: center; }
  .how li { display: flex; align-items: center; gap: 8px; max-width: 230px; text-align: left; font-size: 12px; color: var(--text-2); background: var(--surface-2); border-radius: var(--r); padding: 9px 12px; }
  .how strong { flex: none; display: grid; place-items: center; width: 20px; height: 20px; border-radius: 50%; background: var(--surface-4); font-size: 11px; color: var(--text); }

  .side { display: flex; flex-direction: column; gap: 14px; min-width: 0; }
  .side .card { padding: 14px 16px 16px; display: flex; flex-direction: column; gap: 12px; }

  .team ol { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; }
  .team li { display: flex; gap: 12px; align-items: flex-start; position: relative; padding-bottom: 14px; }
  .team li:last-child { padding-bottom: 0; }
  .team li:not(:last-child)::after {
    content: "";
    position: absolute;
    left: 15px;
    top: 36px;
    bottom: 2px;
    border-left: 2px dashed var(--line-2);
  }
  .team li .grow { display: grid; gap: 1px; }
  .team strong { font-family: var(--font-head); font-size: 13px; }
  .team li span span { font-size: 11.5px; color: var(--text-3); line-height: 1.35; }

  dl { margin: 0; display: grid; gap: 3px; }
  dt { display: flex; align-items: center; gap: 6px; font-size: 11px; color: var(--text-3); margin-top: 6px; }
  dt:first-child { margin-top: 0; }
  dd { margin: 0; font-size: 12px; color: var(--text-2); overflow-wrap: anywhere; }
  .warn-box { font-size: 12px; color: var(--warn); background: var(--warn-soft); border-radius: var(--r-s); padding: 8px 10px; }
  .warn-box code { font-family: var(--font-mono); }
  .facts .btn { align-self: flex-start; }

  @media (max-width: 1020px) {
    .home { grid-template-columns: minmax(0, 1fr); grid-template-rows: auto auto 1fr; padding: 22px 24px 30px; }
    .side { order: -1; display: grid; grid-template-columns: 1fr 1fr; align-items: start; }
    header { order: -2; }
  }
</style>
