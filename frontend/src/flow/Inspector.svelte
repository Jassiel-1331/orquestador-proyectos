<!--
  Panel lateral: lo que entregó el agente seleccionado, su actividad paso a paso
  y los cambios del worktree. Aquí vive tu decisión final (la puerta humana).
-->
<script lang="ts">
  import { api, detail, errMsg, payload, type MCEvent, type Run, type Step } from "../lib/api";
  import DiffView from "../lib/DiffView.svelte";
  import { duration, time, usd } from "../lib/format";
  import Glyph from "../lib/Glyph.svelte";
  import Icon from "../lib/Icon.svelte";
  import RunPanel from "../lib/RunPanel.svelte";
  import { ROLES, roleName, runLabel, skillName, stepLabel, stepPhase, toolFriendly, type RoleId } from "../lib/roles";

  let {
    run,
    step,
    events,
    friendly = false,
    now,
    onapprove,
    onreturn,
    ondiscard,
    oncancel,
    onretry,
    pinned = true,
    onpin,
    onclose,
    tab = $bindable("summary"),
  }: {
    pinned?: boolean;
    onpin?: () => void;
    onclose?: () => void;
    tab?: "summary" | "activity" | "changes";
    run: Run | null;
    step: Step | null;
    events: MCEvent[];
    friendly?: boolean;
    now: number;
    onapprove: () => Promise<void>;
    onreturn: (feedback: string) => Promise<void>;
    ondiscard: () => Promise<void>;
    oncancel: () => Promise<void>;
    onretry: () => Promise<void>;
  } = $props();

  let feedback = $state("");
  let returning = $state(false);
  let busy = $state(false);
  let error = $state("");

  const d = $derived(step ? detail(step) : {});
  const phase = $derived(step ? stepPhase(step) : run?.status === "ejecutando" ? "executing" : run?.status === "revision" ? "validating" : run?.status === "aprobada" ? "done" : run ? "returned" : "queued");

  const stepEvents = $derived(
    (step ? events.filter((e) => e.stepId === step.id) : events).filter((e) => e.type !== "agent.limits").slice(-300)
  );

  // ---------- cambios ----------
  let diff = $state("");
  let diffError = $state("");
  let diffLoading = $state(false);
  async function loadDiff() {
    if (!run) return;
    diffLoading = true;
    diffError = "";
    try {
      diff = await api.GetDiff(run.id);
    } catch (e) {
      diff = "";
      diffError = errMsg(e);
    } finally {
      diffLoading = false;
    }
  }
  $effect(() => {
    if (tab === "changes" && run) {
      // recarga cuando cambia la ejecución o termina un paso
      run.id;
      run.stage;
      run.status;
      loadDiff();
    }
  });
  const diffFiles = $derived([...diff.matchAll(/^diff --git a\/(.*?) b\//gm)].map((m) => m[1]));

  async function act(fn: () => Promise<void>) {
    busy = true;
    error = "";
    try {
      await fn();
      returning = false;
      feedback = "";
    } catch (e) {
      error = errMsg(e);
    } finally {
      busy = false;
    }
  }

  // ---------- actividad ----------
  let logEl: HTMLDivElement | undefined = $state();
  $effect(() => {
    stepEvents.length;
    if (logEl && tab === "activity") {
      const el = logEl;
      const nearEnd = el.scrollHeight - el.scrollTop - el.clientHeight < 80;
      if (nearEnd) requestAnimationFrame(() => (el.scrollTop = el.scrollHeight));
    }
  });

  function evText(e: MCEvent): string {
    if (!friendly) return e.summary;
    const p = payload(e);
    switch (e.type) {
      case "tool.started":
      case "agent.delegated":
        return toolFriendly(String(p.tool ?? ""), p.input);
      case "tool.finished":
        return p.isError ? "Algo no salió bien; lo intenta de otra forma" : "Hecho";
      case "agent.started":
        return "Empieza a trabajar";
      case "agent.finished":
        return "Terminó su parte";
      default:
        return e.summary;
    }
  }
  function evKind(t: string): string {
    if (t === "tool.started") return "tool";
    if (t === "agent.delegated") return "sub";
    if (t === "tool.finished") return "done";
    if (t === "agent.message") return "msg";
    if (t.startsWith("handoff.returned") || t.endsWith("failed")) return "bad";
    if (t.startsWith("handoff")) return "hand";
    if (t === "skills.selected" || t === "skills.loaded") return "skill";
    return "sys";
  }
  const visibleEvents = $derived(stepEvents.filter((e) => e.type !== "tool.finished" || payload(e).isError));

  const SEV: Record<string, string> = { alta: "bad", media: "warn", baja: "" };
</script>

<aside class="inspector" class:floating={!pinned}>
  {#if onpin || onclose}
    <div class="win">
      {#if onpin}
        <button class="ic" onclick={onpin} title={pinned ? "Desfijar: el panel flota y se cierra solo" : "Fijar el panel al lado"} aria-label={pinned ? "Desfijar panel" : "Fijar panel"}>
          <Icon name={pinned ? "unpin" : "pin"} size={15} />
        </button>
      {/if}
      {#if onclose}
        <button class="ic" onclick={onclose} title="Plegar el panel" aria-label="Plegar panel"><Icon name="x" size={15} /></button>
      {/if}
    </div>
  {/if}
  {#if !run}
    <div class="blank">
      <Glyph kind="orb" phase="queued" size={64} />
      <p>{friendly ? "Cuando el equipo empiece, aquí verás lo que hace cada uno." : "Selecciona un paso del flujo para ver su detalle."}</p>
    </div>
  {:else}
    <header class="ph-{phase}">
      {#if step}
        <Glyph kind={ROLES[step.role as RoleId]?.glyph ?? "orb"} {phase} size={46} />
      {:else}
        <Glyph kind="orb" {phase} size={46} />
      {/if}
      <div class="grow">
        <span class="eyebrow">{step ? roleName(step.role, friendly) : `Intento ${run.attempt}`}</span>
        <h3 class="ellipsis">{step ? step.title : runLabel(run.status)}</h3>
        <span class="pill phase">{step ? stepLabel(step.status, friendly) : runLabel(run.status)}</span>
      </div>
    </header>

    <nav class="tabs">
      <button class:on={tab === "summary"} onclick={() => (tab = "summary")}>{friendly ? "Qué hizo" : "Resumen"}</button>
      <button class:on={tab === "activity"} onclick={() => (tab = "activity")}>
        {friendly ? "Paso a paso" : "Actividad"} <span class="count">{visibleEvents.length}</span>
      </button>
      <button class:on={tab === "changes"} onclick={() => (tab = "changes")}>Cambios</button>
    </nav>

    <div class="body">
      {#if tab === "summary"}
        {#if step}
          <div class="metrics">
            <div><span class="eyebrow">Duración</span><strong>{duration(step.startedAt, step.finishedAt || undefined, now)}</strong></div>
            {#if !friendly}
              <div><span class="eyebrow">Turnos</span><strong>{step.turns || "—"}</strong></div>
              <div><span class="eyebrow">Costo est.</span><strong>{usd(step.costUsd)}</strong></div>
            {/if}
          </div>

          {#if d.reason}
            <section class="reason">
              <span class="eyebrow">↩ {friendly ? "Le pidieron corregir" : `Motivo · devuelto por ${roleName(d.from ?? "", false).toLowerCase()}`}</span>
              <p class="selectable">{d.reason}</p>
            </section>
          {/if}

          {#if step.role === "plan" && d.plan}
            <section>
              <p class="lead selectable">{d.plan.resumen}</p>
              <ol class="steps">
                {#each d.plan.pasos as p, i}<li style="animation-delay:{i * 60}ms">{p}</li>{/each}
              </ol>
              {#if d.plan.archivos?.length && !friendly}
                <span class="eyebrow">Archivos previstos</span>
                <div class="files">{#each d.plan.archivos as f}<span class="file mono">{f}</span>{/each}</div>
              {/if}
              {#if d.plan.skills?.length}
                <span class="eyebrow">{friendly ? "Guías que seguirá el programador" : "Skills para el programador"}</span>
                <ul class="skills">
                  {#each d.plan.skills as k}
                    <li><span class="skname mono">{skillName(k.nombre)}</span>{#if k.fuente === "catalogo" && !friendly}<span class="src">catálogo</span>{/if}<span class="why">{k.motivo}</span></li>
                  {/each}
                </ul>
              {/if}
              {#if d.plan.riesgos?.length}
                <span class="eyebrow">Riesgos</span>
                <ul class="risks">{#each d.plan.riesgos as r}<li>{r}</li>{/each}</ul>
              {/if}
            </section>
          {:else if step.role === "review" && d.review}
            <section>
              <span class="verdict {d.review.veredicto === 'aprobado' ? 'ok' : 'bad'}">
                {d.review.veredicto === "aprobado" ? "✓ Aprobado" : "↩ Pide cambios"}
              </span>
              <p class="lead selectable">{d.review.resumen}</p>
              {#each d.review.hallazgos ?? [] as h}
                <div class="finding"><span class="sev {SEV[h.severidad] ?? ''}">{h.severidad}</span><p class="selectable">{h.detalle}</p></div>
              {/each}
            </section>
          {:else if step.role === "test"}
            <section>
              {#if d.command && !friendly}<code class="cmd">{d.command}</code>{/if}
              {#if d.exitCode !== undefined}
                <span class="verdict {d.exitCode === 0 ? 'ok' : 'bad'}">{d.exitCode === 0 ? "✓ Las pruebas pasan" : `✕ Fallan (código ${d.exitCode})`}</span>
              {/if}
              {#if d.output && (!friendly || d.exitCode !== 0)}<pre class="logbox">{d.output}</pre>{/if}
            </section>
          {:else if step.role === "human"}
            <section>
              {#if step.status === "waiting"}
                <p class="lead">{friendly ? "El equipo terminó. Revisa los cambios y decide si se quedan." : "La entrega está lista. Revisa el diff y decide abajo."}</p>
              {:else if step.status === "returned" && d.reason}
                <p class="lead">Lo devolviste con este comentario:</p>
              {:else}
                <p class="lead">{step.summary}</p>
              {/if}
            </section>
            {#if d.merge}
              {@const mg = d.merge}
              <section class="merged">
                <span class="eyebrow">{friendly ? "Qué quedó en tu proyecto" : "Resultado de la fusión"}</span>
                {#if !friendly}
                  <dl class="kv">
                    <dt>Rama</dt><dd class="mono">{mg.branch}</dd>
                    <dt>Commit</dt><dd class="mono selectable">{mg.commit.slice(0, 10)}</dd>
                    <dt>Carpeta</dt><dd class="mono selectable" title={mg.repo}>{mg.repo}</dd>
                  </dl>
                {/if}
                <div class="row" style="gap:6px">
                  <span class="file mono">{mg.files.length} archivo{mg.files.length === 1 ? "" : "s"}</span>
                  <span class="file mono add">+{mg.added}</span>
                  <span class="file mono del">−{mg.deleted}</span>
                </div>
                <ul class="flist">
                  {#each mg.files as f}
                    <li>
                      <span class="st st-{f.status}" title={f.status === "A" ? "nuevo" : f.status === "D" ? "borrado" : "modificado"}>{f.status === "A" ? "nuevo" : f.status === "D" ? "borrado" : "editado"}</span>
                      <span class="mono ellipsis grow" title={f.path}>{f.path}</span>
                      {#if !f.binary && !friendly}<span class="mono add">+{f.added}</span><span class="mono del">−{f.deleted}</span>{/if}
                    </li>
                  {/each}
                </ul>
                <span class="eyebrow" style="margin-top:4px">{friendly ? "Verlo funcionando" : "Levantar el proyecto"}</span>
                {#key run.id}<RunPanel projectId={run.projectId} {friendly} />{/key}
              </section>
            {/if}
          {:else}
            <section>
              {#if d.result}<p class="lead selectable prose">{d.result}</p>{:else}<p class="lead">{step.summary}</p>{/if}
              {#if d.files?.length}
                <span class="eyebrow">{friendly ? "Archivos que cambió" : "Archivos cambiados"}</span>
                <div class="files">{#each d.files as f}<span class="file mono">{f}</span>{/each}</div>
              {/if}
              {#if d.denied?.length}
                <span class="eyebrow">{friendly ? "Lo que no le dejaron hacer" : "Sin permiso"}</span>
                <div class="files">{#each d.denied as f}<span class="file mono">{f}</span>{/each}</div>
              {/if}
            </section>
          {/if}

          {#if d.note}<p class="note">{d.note}</p>{/if}
          {#if d.error}<p class="error-box selectable">{d.error}</p>{/if}
        {:else}
          <section>
            <div class="metrics">
              <div><span class="eyebrow">Duración</span><strong>{duration(run.startedAt, run.finishedAt || undefined, now)}</strong></div>
              {#if !friendly}<div><span class="eyebrow">Costo est.</span><strong>{usd(run.costUsd)}</strong></div>{/if}
            </div>
            {#if run.error}<p class="error-box selectable">{run.error}</p>{/if}
            {#if !friendly}
              <span class="eyebrow">Rama</span>
              <code class="cmd">{run.branch}</code>
            {/if}
          </section>
        {/if}
      {:else if tab === "activity"}
        <div class="log" bind:this={logEl}>
          {#each visibleEvents as e (e.id)}
            <div class="ev {evKind(e.type)}">
              <span class="tick"></span>
              <p class="selectable">{evText(e)}</p>
              <time>{time(e.at)}</time>
            </div>
          {:else}
            <p class="muted">Aún no hay actividad.</p>
          {/each}
        </div>
      {:else}
        <div class="changes">
          <div class="row">
            <span class="eyebrow grow">{diffFiles.length} archivo{diffFiles.length === 1 ? "" : "s"}</span>
            <button class="btn sm ghost" onclick={loadDiff} disabled={diffLoading}>Actualizar</button>
          </div>
          {#if diffError}<p class="muted">{diffError}</p>{:else}<DiffView {diff} />{/if}
        </div>
      {/if}
    </div>

    {#if error}<p class="error-box foot-err">{error}</p>{/if}

    {#if run.status === "revision"}
      <footer class="gate">
        {#if returning}
          <textarea bind:value={feedback} rows="3" placeholder={friendly ? "¿Qué quieres que cambien?" : "Comentarios para el programador…"}></textarea>
          <div class="row">
            <button class="btn ghost" onclick={() => (returning = false)}>Cancelar</button>
            <span class="grow"></span>
            <button class="btn primary" disabled={busy || !feedback.trim()} onclick={() => act(() => onreturn(feedback.trim()))}>
              <Icon name="undo" /> Devolver al equipo
            </button>
          </div>
        {:else}
          <div class="try">
            {#key run.id}<RunPanel projectId={run.projectId} runId={run.id} {friendly} compact />{/key}
          </div>
          <button class="btn ok big" disabled={busy} onclick={() => act(onapprove)}>
            <Icon name="merge" /> {friendly ? "Me gusta, aplicar cambios" : "Aprobar y fusionar"}
          </button>
          <div class="row">
            <button class="btn grow" disabled={busy} onclick={() => (returning = true)}><Icon name="undo" /> {friendly ? "Pedir cambios" : "Devolver"}</button>
            <button class="btn danger" disabled={busy} onclick={() => act(ondiscard)}><Icon name="trash" /> Descartar</button>
          </div>
        {/if}
      </footer>
    {:else if run.status === "ejecutando"}
      <footer class="gate">
        <button class="btn" disabled={busy} onclick={() => act(oncancel)}><Icon name="stop" /> Detener al equipo</button>
      </footer>
    {:else if run.status === "fallida" || run.status === "cancelada" || run.status === "interrumpida"}
      <footer class="gate">
        <button class="btn primary" disabled={busy} onclick={() => act(onretry)}><Icon name="play" /> {friendly ? "Intentar de nuevo" : "Reintentar (nuevo intento)"}</button>
        <button class="btn danger ghost" disabled={busy} onclick={() => act(ondiscard)}><Icon name="trash" /> Descartar cambios</button>
      </footer>
    {/if}
  {/if}
</aside>

<style>
  .inspector { position: relative; display: flex; flex-direction: column; min-height: 0; height: 100%; background: var(--surface); border-left: 1px solid var(--line); }
  .inspector.floating { border: 1px solid var(--line); border-radius: var(--r-l) 0 0 var(--r-l); box-shadow: var(--shadow-l, 0 18px 48px rgba(0, 0, 0, .35)); }
  .win { position: absolute; top: 10px; right: 10px; z-index: 2; display: flex; gap: 2px; }
  .ic { display: grid; place-items: center; width: 28px; height: 28px; border: 0; border-radius: var(--r-s); background: none; color: var(--text-3); cursor: pointer; }
  .ic:hover { background: var(--surface-3); color: var(--text); }
  .blank { flex: 1; display: grid; place-items: center; align-content: center; gap: 16px; text-align: center; padding: 30px; color: var(--text-3); }

  header { display: flex; gap: 12px; align-items: center; padding: 16px 78px 12px 16px; }
  header > div { display: grid; gap: 2px; justify-items: start; }
  header h3 { font-size: 15px; max-width: 100%; }

  .tabs { display: flex; gap: 2px; padding: 0 12px; border-bottom: 1px solid var(--line); }
  .tabs button { font: inherit; font-size: 12.5px; font-weight: 600; color: var(--text-3); background: none; border: 0; padding: 9px 8px; border-bottom: 2px solid transparent; cursor: pointer; display: inline-flex; gap: 5px; align-items: center; }
  .tabs button:hover { color: var(--text); }
  .tabs button.on { color: var(--text); border-bottom-color: var(--primary); }
  .count { font-size: 10.5px; background: var(--surface-3); border-radius: 999px; padding: 0 6px; color: var(--text-2); }

  .body { flex: 1; overflow: auto; padding: 14px 16px; display: flex; flex-direction: column; gap: 14px; min-height: 0; }
  section { display: flex; flex-direction: column; gap: 8px; }

  .metrics { display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; }
  .metrics div { background: var(--surface-2); border-radius: var(--r-s); padding: 7px 9px; display: grid; gap: 1px; }
  .metrics strong { font-family: var(--font-head); font-size: 13.5px; }

  .reason { background: var(--bad-soft); border-radius: var(--r); padding: 9px 11px; gap: 4px; }
  .reason .eyebrow { color: var(--bad); }
  .reason p { font-size: 12.5px; white-space: pre-wrap; max-height: 160px; overflow: auto; }

  .lead { color: var(--text); font-size: 13px; }
  .prose { white-space: pre-wrap; }
  .steps { margin: 0; padding-left: 20px; display: grid; gap: 4px; font-size: 12.5px; color: var(--text-2); }
  .steps li { animation: mc-enter .4s var(--ease-out) both; }
  .risks { margin: 0; padding-left: 18px; font-size: 12.5px; color: var(--warn); }
  .skills { margin: 0; padding: 0; list-style: none; display: grid; gap: 6px; }
  .skills li { display: flex; flex-wrap: wrap; align-items: baseline; gap: 6px; font-size: 12.5px; }
  .skname { font-size: 11.5px; background: var(--surface-3); border-radius: 5px; padding: 1px 7px; color: var(--text); }
  .src { font-size: 10.5px; color: var(--text-3); }
  .why { color: var(--text-2); flex-basis: 100%; }
  .files { display: flex; flex-wrap: wrap; gap: 4px; }
  .file { font-size: 11px; background: var(--surface-3); border-radius: 5px; padding: 1px 7px; color: var(--text-2); }

  .verdict { align-self: flex-start; font-weight: 700; font-size: 12.5px; padding: 3px 10px; border-radius: 999px; animation: mc-pop .45s var(--ease-spring) both; }
  .verdict.ok { background: var(--ok-soft); color: var(--ok); }
  .verdict.bad { background: var(--bad-soft); color: var(--bad); }
  .finding { display: flex; gap: 8px; align-items: flex-start; font-size: 12.5px; }
  .sev { font-family: var(--font-mono); font-size: 10px; text-transform: uppercase; padding: 1px 6px; border-radius: 4px; background: var(--surface-3); color: var(--text-2); flex: none; margin-top: 2px; }
  .sev.bad { background: var(--bad-soft); color: var(--bad); }
  .sev.warn { background: var(--warn-soft); color: var(--warn); }
  .cmd { font-family: var(--font-mono); font-size: 11.5px; background: var(--surface-3); border-radius: 6px; padding: 4px 8px; align-self: flex-start; user-select: text; }
  .note { font-size: 12px; color: var(--warn); background: var(--warn-soft); border-radius: var(--r-s); padding: 7px 10px; }

  .log { display: flex; flex-direction: column; overflow: auto; margin: -4px -6px; }
  .ev { display: grid; grid-template-columns: 10px 1fr auto; gap: 8px; align-items: baseline; padding: 4px 6px; border-radius: 6px; font-size: 12px; animation: mc-fade .3s ease; }
  .ev:hover { background: var(--surface-2); }
  .ev p { color: var(--text-2); word-break: break-word; }
  .ev time { font-family: var(--font-mono); font-size: 10px; color: var(--text-3); }
  .tick { width: 7px; height: 7px; border-radius: 50%; background: var(--line-2); align-self: center; }
  .ev.tool .tick { background: var(--ph-executing); }
  .ev.sub .tick { background: var(--ph-analyzing); }
  .ev.done .tick { background: transparent; border: 1.5px solid var(--ph-done); }
  .ev.msg p { color: var(--text); }
  .ev.msg .tick { background: var(--text); }
  .ev.hand .tick { background: var(--primary); border-radius: 2px; }
  .ev.hand p { font-weight: 600; color: var(--text); }
  .ev.skill .tick { background: var(--ph-analyzing); border-radius: 2px; }
  .ev.skill p { color: var(--text); }
  .ev.bad .tick { background: var(--ph-returned); }
  .ev.bad p { color: var(--bad); font-weight: 600; }

  .changes { display: flex; flex-direction: column; gap: 8px; min-height: 0; }

  .foot-err { margin: 0 16px 8px; }
  .gate { padding: 12px 16px 16px; border-top: 1px solid var(--line); display: flex; flex-direction: column; gap: 8px; background: var(--surface-2); animation: mc-enter .35s var(--ease-out); }
  .gate .big { height: 38px; font-size: 14px; }
  .merged { gap: 8px; }
  .kv { display: grid; grid-template-columns: auto 1fr; gap: 3px 10px; margin: 0; font-size: 12px; }
  .kv dt { color: var(--text-3); }
  .kv dd { margin: 0; color: var(--text-2); overflow-wrap: anywhere; }
  .add { color: var(--ok); }
  .del { color: var(--bad); }
  .flist { list-style: none; margin: 0; padding: 0; display: grid; gap: 3px; max-height: 220px; overflow: auto; }
  .flist li { display: flex; align-items: center; gap: 7px; font-size: 11.5px; min-width: 0; }
  .flist .grow { min-width: 0; color: var(--text-2); }
  .flist .mono.add, .flist .mono.del { font-size: 10.5px; flex: none; }
  .st { flex: none; font-size: 10px; font-weight: 700; border-radius: 4px; padding: 0 5px; background: var(--surface-3); color: var(--text-2); }
  .st-A { background: var(--ok-soft); color: var(--ok); }
  .st-D { background: var(--bad-soft); color: var(--bad); }
  .try { padding-bottom: 10px; margin-bottom: 2px; border-bottom: 1px solid var(--line); }
</style>
