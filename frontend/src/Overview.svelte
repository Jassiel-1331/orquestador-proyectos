<!-- Vista general: todos los proyectos y lo que necesita atención. -->
<script lang="ts">
  import type { ProjectSummary } from "./lib/api";
  import { ago } from "./lib/format";
  import Glyph from "./lib/Glyph.svelte";
  import Icon from "./lib/Icon.svelte";
  import { prefs } from "./lib/prefs.svelte";
  import type { Phase } from "./lib/roles";

  let { projects, onopen, oncreate }: { projects: ProjectSummary[]; onopen: (id: string) => void; oncreate: () => void } = $props();

  const c = (p: ProjectSummary, k: string) => p.counts?.[k] ?? 0;
  const total = (k: string) => projects.reduce((n, p) => n + c(p, k), 0);

  function phaseOf(p: ProjectSummary): Phase {
    if (c(p, "ejecutando")) return "executing";
    if (c(p, "revision")) return "validating";
    if (c(p, "fallida")) return "returned";
    if (c(p, "completada")) return "done";
    return "queued";
  }
  const friendly = $derived(prefs.friendly);
</script>

<div class="overview">
  <header>
    <div>
      <span class="eyebrow">Mission Control</span>
      <h1>{friendly ? "Tus proyectos" : "Vista general"}</h1>
    </div>
    <button class="btn primary" onclick={oncreate}><Icon name="plus" /> Nuevo proyecto</button>
  </header>

  <div class="stats">
    <div class="stat ph-executing"><Glyph kind="gears" phase={total("ejecutando") ? "executing" : "queued"} idle={!total("ejecutando")} size={34} badge={false} />
      <span><strong>{total("ejecutando")}</strong>{friendly ? "en marcha" : "tareas en curso"}</span></div>
    <div class="stat ph-validating"><Glyph kind="trajectory" phase={total("revision") ? "validating" : "queued"} idle={!total("revision")} size={34} badge={false} />
      <span><strong>{total("revision")}</strong>{friendly ? "esperan tu visto bueno" : "para revisar"}</span></div>
    <div class="stat ph-returned"><Glyph kind="radar" phase={total("fallida") ? "returned" : "queued"} idle={!total("fallida")} size={34} badge={false} />
      <span><strong>{total("fallida")}</strong>{friendly ? "necesitan ayuda" : "fallidas"}</span></div>
    <div class="stat ph-done"><Glyph kind="ring" phase={total("completada") ? "done" : "queued"} idle={!total("completada")} size={34} badge={false} />
      <span><strong>{total("completada")}</strong>{friendly ? "terminadas" : "entregadas"}</span></div>
  </div>

  {#if projects.length === 0}
    <div class="hero card">
      <Glyph kind="constellation" phase="analyzing" size={96} badge={false} />
      <h2>Tu equipo de agentes está listo</h2>
      <p class="soft">Registra un repositorio git. Cada tarea la planifica, programa, prueba y revisa un equipo de agentes de Claude Code en una copia aislada; tú decides al final si los cambios se quedan.</p>
      <button class="btn primary" onclick={oncreate}><Icon name="folder" /> Añadir un proyecto</button>
    </div>
  {:else}
    <div class="grid">
      {#each projects as p, i (p.id)}
        {@const ph = phaseOf(p)}
        <button class="proj card ph-{ph}" style="animation-delay:{i * 40}ms" onclick={() => onopen(p.id)}>
          <div class="row">
            <Glyph kind="orb" phase={ph} size={40} idle={ph === "queued"} />
            <div class="grow">
              <h3 class="ellipsis">{p.name}</h3>
              {#if !friendly}<span class="mono muted ellipsis path">{p.repoPath}</span>{/if}
            </div>
          </div>
          <div class="counts">
            {#each [["ejecutando", "en curso"], ["revision", "revisar"], ["pendiente", "pendientes"], ["completada", "hechas"]] as [k, label]}
              <span class:hot={c(p, k) > 0 && (k === "ejecutando" || k === "revision")}><strong>{c(p, k)}</strong> {label}</span>
            {/each}
          </div>
          {#if p.lastEvent}
            <p class="last ellipsis"><span class="muted">{ago(p.lastEvent.at)} ·</span> {p.lastEvent.summary}</p>
          {:else}
            <p class="last muted">Sin actividad todavía</p>
          {/if}
        </button>
      {/each}
    </div>
  {/if}
</div>

<style>
  .overview { min-height: 100%; padding: 26px 36px 36px; display: flex; flex-direction: column; gap: 18px; max-width: 1560px; margin: 0 auto; }
  header { display: flex; align-items: flex-end; justify-content: space-between; }
  header h1 { font-size: 26px; }

  .stats { display: grid; grid-template-columns: repeat(4, 1fr); gap: 10px; }
  .stat { display: flex; align-items: center; gap: 12px; background: var(--surface); border: 1px solid var(--line); border-radius: var(--r-l); padding: 12px 14px; }
  .stat span { display: grid; font-size: 12px; color: var(--text-3); line-height: 1.2; }
  .stat strong { font-family: var(--font-head); font-size: 22px; color: var(--text); }

  .grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(340px, 1fr)); gap: 14px; }
  .proj { display: grid; gap: 12px; padding: 16px; text-align: left; font: inherit; color: inherit; cursor: pointer; animation: mc-enter .4s var(--ease-out) both; transition: transform .15s, box-shadow .15s, border-color .15s; }
  .proj:hover { transform: translateY(-2px); box-shadow: var(--shadow); border-color: var(--line-2); }
  .proj .grow { display: grid; }
  .path { font-size: 11px; }
  .counts { display: flex; gap: 12px; font-size: 11.5px; color: var(--text-3); flex-wrap: wrap; }
  .counts strong { color: var(--text-2); font-family: var(--font-head); }
  .counts .hot, .counts .hot strong { color: var(--pc); }
  .last { font-size: 12px; color: var(--text-2); }

  .hero { flex: 1; min-height: 380px; display: flex; flex-direction: column; align-items: center; justify-content: center; text-align: center; gap: 12px; padding: 48px 24px; }
  .hero p { max-width: 520px; }
</style>
