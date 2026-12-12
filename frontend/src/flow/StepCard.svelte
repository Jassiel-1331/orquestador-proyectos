<!--
  Tarjeta de un paso del equipo dentro del carril de su rol. Mientras el agente
  trabaja muestra en vivo sus últimas acciones; al terminar, lo que entregó.
-->
<script lang="ts">
  import { detail, type Step } from "../lib/api";
  import type { StepActivity } from "../lib/activity";
  import Glyph from "../lib/Glyph.svelte";
  import PhaseDot from "../lib/PhaseDot.svelte";
  import { ROLES, stepLabel, stepPhase, type RoleId } from "../lib/roles";

  let {
    step,
    act,
    width,
    height,
    selected = false,
    friendly = false,
    onselect,
  }: { step: Step; act?: StepActivity; width: number; height: number; selected?: boolean; friendly?: boolean; onselect: () => void } = $props();

  const phase = $derived(stepPhase(step));
  const d = $derived(detail(step));
  const running = $derived(step.status === "running");

  // Filas de acciones en vivo que caben en la tarjeta.
  const feedRows = $derived(Math.max(1, Math.floor((height - 64) / 19)));
  const feed = $derived(running ? (act?.feed ?? []).slice(-feedRows) : []);

  // Línea principal cuando no está trabajando: lo que entregó o lo que espera.
  const line = $derived.by(() => {
    if (running) return friendly ? "Preparándose…" : "Iniciando agente…";
    if (step.role === "human" && step.status === "waiting")
      return friendly ? "Revisa el resultado y decide." : "Aprobar, devolver o descartar.";
    if (step.role === "human" && step.status === "returned" && d.reason) return "“" + d.reason + "”";
    if (step.role === "plan" && d.plan) return d.plan.resumen;
    if (step.role === "review" && d.review?.resumen) return d.review.resumen;
    if (step.role === "implement" && d.result) return d.result;
    return step.summary;
  });

  type Chip = { text: string; tone?: "ok" | "bad" | "warn" };
  const chips = $derived.by<Chip[]>(() => {
    const out: Chip[] = [];
    if (step.role === "plan" && d.plan) out.push({ text: `${d.plan.pasos.length} pasos` });
    if (step.role === "plan" && d.plan?.skills?.length) out.push({ text: d.plan.skills.length === 1 ? "1 skill" : `${d.plan.skills.length} skills` });
    if (step.role === "implement") {
      const files = d.files?.length ? d.files : (act?.files ?? []);
      if (files.length) {
        const names = files.map((f) => f.split(/[\\/]/).pop() ?? f);
        out.push({ text: names[0] });
        if (names.length > 1) out.push({ text: `+${names.length - 1}` });
      }
    }
    if (step.role === "test" && !running && d.exitCode !== undefined)
      out.push(d.exitCode === 0 ? { text: friendly ? "todo bien" : "exit 0", tone: "ok" } : { text: `exit ${d.exitCode}`, tone: "bad" });
    if (step.role === "review" && d.review) {
      const n = d.review.hallazgos?.length ?? 0;
      out.push(d.review.veredicto === "aprobado" ? { text: "aprobado", tone: "ok" } : { text: "pide cambios", tone: "bad" });
      if (n && !friendly) out.push({ text: `${n} hallazgo${n > 1 ? "s" : ""}` });
    }
    if (step.status === "warn") out.push({ text: "aviso", tone: "warn" });
    return out;
  });
</script>

<button
  class="card-step ph-{phase}"
  class:running
  class:selected
  class:returned={phase === "returned"}
  class:waiting={step.status === "waiting"}
  style="width:{width}px;height:{height}px"
  onclick={onselect}
>
  <div class="top">
    <Glyph kind={ROLES[step.role as RoleId]?.glyph ?? "orb"} {phase} size={22} badge={false} />
    <span class="eyebrow ellipsis grow">{step.title}{step.iteration > 1 ? ` · ${step.iteration}ª` : ""}</span>
    <span class="pill phase"><PhaseDot {phase} size={11} />{stepLabel(step.status, friendly)}</span>
  </div>

  {#if running && feed.length}
    <ol class="feed">
      {#each feed as f (f.id)}
        <li class:done={f.done} class:err={f.error} class:say={!f.tool}>
          <span class="tick"></span>
          <span class="ellipsis" class:mono={!friendly && !!f.tool}>{friendly ? f.friendly : f.text}</span>
        </li>
      {/each}
    </ol>
  {:else}
    <p class="line" style="-webkit-line-clamp:{Math.max(2, Math.floor((height - 62) / 17))}">
      {line}{#if running}<span class="caret"></span>{/if}
    </p>
  {/if}

  <div class="bottom">
    {#each chips as c}
      <span class="chip {c.tone ?? ''}">{c.text}</span>
    {/each}
    {#if running && act?.tools && !friendly}
      <span class="chip">{act.tools} acciones</span>
    {/if}
    <span class="grow"></span>
    {#if !friendly && step.costUsd > 0}
      <span class="meta mono">${step.costUsd.toFixed(3)}</span>
    {/if}
  </div>
</button>

<style>
  .card-step {
    position: absolute;
    padding: 9px 11px 8px;
    display: flex;
    flex-direction: column;
    gap: 6px;
    text-align: left;
    font: inherit;
    color: var(--text);
    background: var(--surface);
    border: 1px solid var(--line);
    border-radius: var(--r-l);
    box-shadow: var(--shadow-s);
    cursor: pointer;
    overflow: hidden;
    animation: mc-enter .45s var(--ease-out) both;
    transition: border-color .2s, box-shadow .2s, transform .15s, height .35s var(--ease-out);
  }
  .card-step:hover { transform: translateY(-1px); box-shadow: var(--shadow); }
  /* Sin bordes ni fondos de color: la fase la cuentan la figura y el indicador animado. */
  .card-step.running { box-shadow: var(--shadow); }
  .card-step.selected { border-color: var(--text-3); box-shadow: 0 0 0 3px var(--surface-4), var(--shadow); }
  .card-step.returned { animation: mc-enter .45s var(--ease-out) both, mc-shake .4s ease-in-out .45s 2; }

  .top { display: flex; align-items: center; gap: 7px; min-width: 0; }
  .top .eyebrow { font-size: 10.5px; min-width: 0; }
  .pill { height: 18px; font-size: 10.5px; padding: 0 7px; flex: none; }

  .line {
    flex: 1;
    font-size: 12.5px;
    line-height: 1.38;
    color: var(--text-2);
    display: -webkit-box;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
  .caret { display: inline-block; width: 6px; height: 11px; margin-left: 3px; vertical-align: -1px; background: var(--pc); animation: mc-blink 1s steps(2) infinite; }

  .feed { flex: 1; list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; justify-content: flex-end; gap: 2px; overflow: hidden; }
  .feed li { display: flex; align-items: center; gap: 7px; height: 17px; font-size: 11.5px; color: var(--text); animation: feed-in .35s var(--ease-out) both; }
  .feed li .mono { font-size: 10.8px; }
  .feed li.done { color: var(--text-3); }
  .feed li.say { color: var(--text-2); font-style: italic; }
  .tick { flex: none; width: 7px; height: 7px; border-radius: 50%; background: var(--pc); box-shadow: 0 0 0 3px color-mix(in srgb, var(--pc) 22%, transparent); animation: mc-breathe 1.2s ease-in-out infinite; }
  .feed li.done .tick { background: transparent; border: 1.5px solid var(--line-2); box-shadow: none; animation: none; }
  .feed li.err .tick { background: var(--ph-returned); border: 0; }
  .feed li.say .tick { border-radius: 2px; background: var(--text-3); box-shadow: none; animation: none; }
  @keyframes feed-in { from { opacity: 0; transform: translateY(6px); } }

  .bottom { display: flex; align-items: center; gap: 4px; min-height: 18px; overflow: hidden; }
  .chip {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    height: 18px;
    padding: 0 6px;
    border-radius: 5px;
    font-family: var(--font-mono);
    font-size: 10.5px;
    background: var(--surface-3);
    color: var(--text-2);
    max-width: 130px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    flex: none;
  }
  .chip.ok { background: var(--ok-soft); color: var(--ok); }
  .chip.bad { background: var(--bad-soft); color: var(--bad); }
  .chip.warn { background: var(--warn-soft); color: var(--warn); }
  .meta { font-size: 10px; color: var(--text-3); }
</style>
