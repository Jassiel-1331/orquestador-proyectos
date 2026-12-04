<script lang="ts">
  import { onMount } from "svelte";
  import { api, demo, errMsg, onChanged, type Project, type ProjectSummary, type Task } from "./lib/api";
  import Glyph from "./lib/Glyph.svelte";
  import Icon from "./lib/Icon.svelte";
  import PhaseDot from "./lib/PhaseDot.svelte";
  import { prefs } from "./lib/prefs.svelte";
  import { taskPhase, type Phase } from "./lib/roles";
  import Overview from "./Overview.svelte";
  import ProjectForm from "./ProjectForm.svelte";
  import ProjectHome from "./ProjectHome.svelte";
  import ProjectSettings from "./ProjectSettings.svelte";
  import TaskForm from "./TaskForm.svelte";
  import TaskView from "./TaskView.svelte";

  let projects = $state<ProjectSummary[]>([]);
  let projectId = $state<string | null>(null);
  let project = $state<Project | null>(null);
  let tasks = $state<Task[]>([]);
  let taskId = $state<string | null>(null);

  let creatingProject = $state(false);
  let taskForm = $state<{ task: Task | null } | null>(null);
  let settings = $state(false);
  let claude = $state({ found: true, version: "" });
  let error = $state("");

  async function loadProjects() {
    try {
      projects = (await api.ListProjects()) ?? [];
    } catch (e) {
      error = errMsg(e);
    }
  }

  async function loadProject() {
    if (!projectId) {
      project = null;
      tasks = [];
      return;
    }
    const id = projectId;
    const [p, ts] = await Promise.all([api.GetProject(id), api.ListTasks(id)]);
    if (id !== projectId) return;
    project = p;
    tasks = ts ?? [];
  }

  $effect(() => {
    projectId;
    loadProject().catch((e) => (error = errMsg(e)));
  });

  onMount(() => {
    loadProjects();
    api.Status().then((s) => (claude = { found: s.claudeFound, version: s.claudeVersion }));
    return onChanged((c) => {
      loadProjects();
      if (c.projectId && c.projectId === projectId) api.ListTasks(c.projectId).then((ts) => (tasks = ts ?? []));
    });
  });

  function openProject(id: string) {
    projectId = id;
    taskId = null;
  }

  function projPhase(p: ProjectSummary): Phase | null {
    const c = p.counts ?? {};
    if (c["ejecutando"]) return "executing";
    if (c["revision"]) return "validating";
    if (c["fallida"]) return "returned";
    return null;
  }

  async function taskSaved(id: string, start: boolean) {
    taskForm = null;
    if (projectId) tasks = (await api.ListTasks(projectId)) ?? [];
    if (start) {
      try {
        await api.StartTask(id);
      } catch (e) {
        error = errMsg(e);
      }
    }
    taskId = id;
  }

  const attention = $derived(projects.reduce((n, p) => n + (p.counts?.["revision"] ?? 0), 0));
</script>

<div class="shell">
  <aside>
    <button class="brand" onclick={() => { projectId = null; taskId = null; }}>
      <Glyph kind="orb" phase={projects.some((p) => p.counts?.["ejecutando"]) ? "executing" : "queued"} size={26} badge={false} />
      <span>Mission Control</span>
      {#if demo}<span class="demo">demo</span>{/if}
    </button>

    <nav>
      <button class="nav-item" class:sel={!projectId} onclick={() => { projectId = null; taskId = null; }}>
        <Icon name="home" size={15} /> <span class="grow">{prefs.friendly ? "Inicio" : "Vista general"}</span>
        {#if attention}<span class="badge">{attention}</span>{/if}
      </button>

      <h4 class="eyebrow">Proyectos</h4>
      {#each projects as p (p.id)}
        {@const ph = projPhase(p)}
        <button class="nav-item" class:sel={projectId === p.id && !taskId} onclick={() => openProject(p.id)}>
          {#if ph}<PhaseDot phase={ph} size={14} />{:else}<span class="dot"></span>{/if}
          <span class="grow ellipsis">{p.name}</span>
        </button>
        {#if projectId === p.id}
          <div class="tasks">
            {#each tasks as t (t.id)}
              <button class="task-item" class:sel={taskId === t.id} onclick={() => (taskId = t.id)}>
                <PhaseDot phase={taskPhase(t.status)} size={12} />
                <span class="grow ellipsis">{t.title}</span>
              </button>
            {/each}
            <button class="task-item add" onclick={() => (taskForm = { task: null })}><Icon name="plus" size={12} /> Nueva tarea</button>
          </div>
        {/if}
      {:else}
        <p class="muted small">Aún no hay proyectos.</p>
      {/each}
      <button class="nav-item add" onclick={() => (creatingProject = true)}><Icon name="plus" size={15} /> Nuevo proyecto</button>
    </nav>

    <footer>
      <button class="switch" class:on={prefs.friendly} onclick={() => prefs.toggleFriendly()} role="switch" aria-checked={prefs.friendly}>
        <span class="knob"></span>
        <span>Modo sencillo</span>
      </button>
      <div class="row">
        <span class="claude grow ellipsis" class:bad={!claude.found} title={claude.version}>
          {claude.found ? `Claude Code ${claude.version.split(" ")[0]}` : "Claude Code no encontrado"}
        </span>
        <button class="icon-btn" onclick={() => prefs.toggleTheme()} title="Cambiar tema" aria-label="Cambiar tema">
          <Icon name={prefs.theme === "dark" ? "sun" : "moon"} />
        </button>
      </div>
    </footer>
  </aside>

  <main>
    {#if error}
      <div class="error-box toast" role="alert">
        <span class="grow">{error}</span>
        <button class="icon-btn" onclick={() => (error = "")} aria-label="Cerrar"><Icon name="x" size={14} /></button>
      </div>
    {/if}

    {#if project && taskId}
      {#key taskId}
        <TaskView {project} {taskId} onedit={(t) => (taskForm = { task: t })} />
      {/key}
    {:else if project}
      <div class="scroll">
        <ProjectHome {project} {tasks} onopen={(id) => (taskId = id)} oncreate={() => (taskForm = { task: null })} onsettings={() => (settings = true)} />
      </div>
    {:else}
      <div class="scroll">
        <Overview {projects} onopen={openProject} oncreate={() => (creatingProject = true)} />
      </div>
    {/if}
  </main>
</div>

{#if creatingProject}
  <ProjectForm onclose={() => (creatingProject = false)} oncreated={(id) => { creatingProject = false; loadProjects(); openProject(id); }} />
{/if}
{#if taskForm && projectId}
  <TaskForm projectId={projectId} task={taskForm.task} onclose={() => (taskForm = null)} onsaved={taskSaved} />
{/if}
{#if settings && project}
  <ProjectSettings
    {project}
    onclose={() => (settings = false)}
    onsaved={() => { settings = false; loadProject(); loadProjects(); }}
    ondeleted={() => { settings = false; projectId = null; loadProjects(); }}
  />
{/if}

<style>
  .shell { display: grid; grid-template-columns: 236px 1fr; height: 100%; }
  aside { display: flex; flex-direction: column; min-height: 0; background: var(--surface-2); border-right: 1px solid var(--line); padding: 12px 10px; gap: 12px; }

  .brand { display: flex; align-items: center; gap: 9px; padding: 4px 8px; background: none; border: 0; font: inherit; font-family: var(--font-head); font-weight: 800; font-size: 15px; color: var(--text); cursor: pointer; text-align: left; }
  .demo { font-family: var(--font-mono); font-size: 9.5px; font-weight: 600; color: var(--violet); background: var(--violet-soft); padding: 1px 6px; border-radius: 999px; }

  nav { flex: 1; overflow: auto; display: flex; flex-direction: column; gap: 1px; min-height: 0; }
  nav h4 { padding: 14px 10px 4px; }
  .nav-item, .task-item {
    display: flex; align-items: center; gap: 9px; width: 100%;
    background: none; border: 1px solid transparent; border-radius: var(--r-s);
    font: inherit; color: var(--text-2); text-align: left; cursor: pointer;
    padding: 6px 10px;
    transition: background-color .15s, color .15s;
  }
  .nav-item:hover, .task-item:hover { background: var(--surface-3); color: var(--text); }
  .nav-item.sel, .task-item.sel { background: var(--surface); border-color: var(--line); color: var(--text); font-weight: 600; box-shadow: var(--shadow-s); }
  .nav-item.add, .task-item.add { color: var(--text-3); }
  .tasks { display: flex; flex-direction: column; gap: 1px; margin: 1px 0 6px 14px; padding-left: 8px; border-left: 1px solid var(--line-2); }
  .task-item { font-size: 12.5px; padding: 5px 8px; }
  .dot { width: 8px; height: 8px; margin: 0 3px; border-radius: 50%; background: var(--line-2); flex: none; }
  .badge { background: var(--ph-validating); color: white; font-size: 10.5px; font-weight: 700; border-radius: 999px; padding: 0 7px; line-height: 18px; }
  .small { font-size: 12px; padding: 4px 10px; }

  footer { display: grid; gap: 8px; padding: 10px 6px 2px; border-top: 1px solid var(--line); }
  .claude { font-size: 11px; color: var(--text-3); }
  .claude.bad { color: var(--bad); font-weight: 600; }

  .switch { display: flex; align-items: center; gap: 9px; background: none; border: 0; font: inherit; font-size: 12.5px; font-weight: 600; color: var(--text-2); cursor: pointer; padding: 2px 4px; }
  .knob { width: 30px; height: 18px; border-radius: 999px; background: var(--line-2); position: relative; transition: background-color .2s; flex: none; }
  .knob::after { content: ""; position: absolute; top: 2px; left: 2px; width: 14px; height: 14px; border-radius: 50%; background: white; box-shadow: var(--shadow-s); transition: transform .25s var(--ease-spring); }
  .switch.on .knob { background: var(--ph-done); }
  .switch.on .knob::after { transform: translateX(12px); }
  .switch.on { color: var(--text); }

  main { min-width: 0; min-height: 0; position: relative; display: flex; flex-direction: column; }
  .scroll { overflow: auto; flex: 1; min-height: 0; }
  .toast { position: absolute; top: 12px; left: 50%; transform: translateX(-50%); z-index: 30; display: flex; align-items: center; gap: 10px; min-width: 360px; max-width: 70%; box-shadow: var(--shadow); animation: mc-enter .3s var(--ease-out); }
</style>
