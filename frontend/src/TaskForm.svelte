<script lang="ts">
  import { api, errMsg, type Task } from "./lib/api";
  import Modal from "./lib/Modal.svelte";
  import { prefs } from "./lib/prefs.svelte";

  let {
    projectId,
    task = null,
    onclose,
    onsaved,
  }: { projectId: string; task?: Task | null; onclose: () => void; onsaved: (id: string, start: boolean) => void } = $props();

  // svelte-ignore state_referenced_locally
  let title = $state(task?.title ?? "");
  // svelte-ignore state_referenced_locally
  let goal = $state(task?.goal ?? "");
  // svelte-ignore state_referenced_locally
  let acceptance = $state(task?.acceptance ?? "");
  let error = $state("");
  let busy = $state(false);

  async function save(start: boolean) {
    busy = true;
    error = "";
    try {
      if (task) {
        await api.UpdateTask(task.id, title, goal, acceptance);
        onsaved(task.id, start);
      } else {
        const t = await api.CreateTask(projectId, title, goal, acceptance);
        onsaved(t.id, start);
      }
    } catch (e) {
      error = errMsg(e);
    } finally {
      busy = false;
    }
  }
</script>

<Modal title={task ? "Editar tarea" : "Nueva tarea"} {onclose}>
  <form class="col" style="gap:14px" onsubmit={(e) => { e.preventDefault(); save(false); }}>
    <label class="field">{prefs.friendly ? "¿Qué necesitas?" : "Título"}
      <input bind:value={title} placeholder="Ej.: Añadir modo oscuro a la página de ajustes" />
    </label>
    <label class="field">{prefs.friendly ? "Cuéntalo con más detalle" : "Objetivo"}
      <textarea bind:value={goal} rows="4" placeholder="Qué debe lograr el cambio y cualquier contexto útil."></textarea>
    </label>
    <label class="field">{prefs.friendly ? "¿Cómo sabremos que está bien?" : "Criterios de aceptación"}
      <textarea bind:value={acceptance} rows="3" placeholder="- El botón cambia el tema&#10;- Las pruebas pasan"></textarea>
      <span class="hint">El revisor y las pruebas usan esto para decidir si el trabajo está listo.</span>
    </label>
    {#if error}<p class="error-box">{error}</p>{/if}
    <div class="row" style="justify-content:flex-end">
      <button type="button" class="btn ghost" onclick={onclose}>Cancelar</button>
      <button class="btn" disabled={busy || !title.trim()}>Guardar</button>
      <button type="button" class="btn primary" disabled={busy || !title.trim()} onclick={() => save(true)}>Guardar e iniciar</button>
    </div>
  </form>
</Modal>
