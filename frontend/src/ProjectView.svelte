<script lang="ts">
  import { onMount } from "svelte";
  import { api, onChanged, errMsg, type Project, type Task } from "./lib/api";
  import { taskStatus } from "./lib/format";
  import Chip from "./lib/Chip.svelte";
  import TaskDetail from "./TaskDetail.svelte";

  let { projectId, ondeleted }: { projectId: string; ondeleted: () => void } = $props();

  let project = $state<Project | null>(null);
  let tasks = $state<Task[]>([]);
  let selectedTask = $state<string | null>(null);
  let error = $state("");

  // formulario de tarea
  let newOpen = $state(false);
  let title = $state("");
  let goal = $state("");
  let acceptance = $state("");

  // ajustes
  let settingsOpen = $state(false);
  let editBranch = $state("");
  let editTest = $state("");

  async function load() {
    try {
      project = await api.GetProject(projectId);
      tasks = await api.ListTasks(projectId);
      if (!selectedTask && tasks.length) selectedTask = tasks[0].id;
    } catch (e) {
      error = errMsg(e);
    }
  }

  onMount(() => {
    load();
    return onChanged((c) => { if (c.projectId === projectId) load(); });
  });

  async function createTask(ev: SubmitEvent) {
    ev.preventDefault();
    error = "";
    try {
      const t = await api.CreateTask(projectId, title, goal, acceptance);
      title = goal = acceptance = "";
      newOpen = false;
      await load();
      selectedTask = t.id;
    } catch (e) {
      error = errMsg(e);
    }
  }

  function openSettings() {
    if (!project) return;
    editBranch = project.baseBranch;
    editTest = project.testCommand;
    settingsOpen = !settingsOpen;
  }

  async function saveSettings() {
    if (!project) return;
    error = "";
    try {
      await api.UpdateProject({ ...project, baseBranch: editBranch.trim(), testCommand: editTest.trim() });
      settingsOpen = false;
      await load();
    } catch (e) {
      error = errMsg(e);
    }
  }

  async function removeProject() {
    if (!project || !confirm(`¿Quitar "${project.name}" de Mission Control? El repositorio no se borra.`)) return;
    try {
      await api.DeleteProject(project.id);
      ondeleted();
    } catch (e) {
      error = errMsg(e);
    }
  }

  const selected = $derived(tasks.find((t) => t.id === selectedTask) ?? null);
</script>

{#if project}
  <div class="layout">
    <header class="head">
      <div class="grow">
        <h1>{project.name}</h1>
        <div class="mono muted ellipsis">{project.repoPath} · rama <b>{project.baseBranch}</b> · pruebas: {project.testCommand || "sin configurar"}</div>
      </div>
      <button onclick={openSettings}>Ajustes</button>
    </header>

    {#if settingsOpen}
      <div class="card settings">
        <label>Rama base <input class="mono" bind:value={editBranch} /></label>
        <label>Comando de pruebas <input class="mono" bind:value={editTest} placeholder="npm test" /></label>
        <div class="row">
          <button class="primary" onclick={saveSettings}>Guardar</button>
          <button onclick={() => (settingsOpen = false)}>Cerrar</button>
          <span class="grow"></span>
          <button class="danger" onclick={removeProject}>Quitar proyecto</button>
        </div>
      </div>
    {/if}

    {#if error}<p class="error">{error}</p>{/if}

    <div class="cols">
      <section class="tasks">
        <div class="row"><h3 class="grow">Tareas</h3><button onclick={() => (newOpen = !newOpen)}>+ Tarea</button></div>

        {#if newOpen}
          <form class="card newtask" onsubmit={createTask}>
            <label>Título <input bind:value={title} placeholder="Ej.: Añadir validación al formulario de registro" /></label>
            <label>Objetivo <textarea bind:value={goal} placeholder="Qué debe lograr y por qué"></textarea></label>
            <label>Criterios de aceptación <textarea bind:value={acceptance} placeholder="- El email inválido muestra un error&#10;- Las pruebas pasan"></textarea></label>
            <div class="row"><button class="primary" disabled={!title.trim()}>Crear</button><button type="button" onclick={() => (newOpen = false)}>Cancelar</button></div>
          </form>
        {/if}

        {#each tasks as t (t.id)}
          {@const [label, tone] = taskStatus(t.status)}
          <button class="card task" class:sel={t.id === selectedTask} onclick={() => (selectedTask = t.id)}>
            <span class="grow ellipsis">{t.title}</span>
            <Chip {label} {tone} />
          </button>
        {:else}
          {#if !newOpen}<p class="muted">Crea la primera tarea para que un agente la resuelva.</p>{/if}
        {/each}
      </section>

      <section class="detail">
        {#if selected}
          {#key selected.id}
            <TaskDetail task={selected} onchanged={load} ondeleted={() => { selectedTask = null; load(); }} />
          {/key}
        {:else}
          <p class="muted">Selecciona una tarea.</p>
        {/if}
      </section>
    </div>
  </div>
{/if}

<style>
  .layout { padding: 24px 28px; display: grid; gap: 16px; }
  .head { display: flex; gap: 12px; align-items: flex-start; }
  .head .mono { margin-top: 4px; }
  .settings { padding: 16px; display: grid; gap: 12px; max-width: 640px; }
  .cols { display: grid; grid-template-columns: minmax(260px, 340px) 1fr; gap: 20px; align-items: start; }
  .tasks { display: grid; gap: 8px; }
  .task { display: flex; gap: 10px; align-items: center; text-align: left; padding: 10px 12px; width: 100%; }
  .task.sel { border-color: var(--accent); box-shadow: 0 0 0 1px var(--accent) inset; }
  .newtask { padding: 14px; display: grid; gap: 10px; }
  .detail { min-width: 0; }
</style>
