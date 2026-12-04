<!-- Tarjeta de un paso del equipo dentro del carril de su rol. -->
<script lang="ts">
  import { detail, type Step } from "../lib/api";
  import type { StepActivity } from "../lib/activity";
  import Glyph from "../lib/Glyph.svelte";
  import { stepLabel, stepPhase } from "../lib/roles";

  let {
    step,
    act,
    selected = false,
    friendly = false,
    onselect,
  }: { step: Step; act?: StepActivity; selected?: boolean; friendly?: boolean; onselect: () => void } = $props();

  const phase = $derived(stepPhase(step));
  const d = $derived(detail(step));
  const running = $derived(step.status === "running");

  // Línea principal: lo que el agente hace ahora o lo que entregó.
  const line = $derived.by(() => {
    if (running) {
      if (!act?.lastAt) return friendly ? "Preparándose…" : "Iniciando agente…";
      return friendly ? act.lastFriendly : act.lastText;
    }
    if (step.role === "human" && step.status === "waiting")
      return friendly ? "Revisa el resultado y decide." : "Aprobar, devolver o descartar.";
    if (step.role === "human" && step.status === "returned" && d.reason) return "“" + d.reason + "”";
    if (step.role === "plan" && d.plan) return d.plan.resumen;
    if (step.role === "review" && d.review?.resumen) return d.review.resumen;
    return step.summary;
  });

  type Chip = { text: string; tone?: "ok" | "bad" | "warn" };
  const chips = $derived.by<Chip[]>(() => {
    const out: Chip[] = [];
    if (step.role === "plan" && d.plan) out.push({ text: `${d.plan.pasos.length} pasos` });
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
  onclick={onselect}
>
  <div class="top">
    <span class="eyebrow ellipsis">{friendly ? "" : `#${step.seq} · `}{step.title}{step.iteration > 1 ? ` · ${step.iteration}ª` : ""}</span>
    <span class="pill phase">{stepLabel(step.status, friendly)}</span>
  </div>

  <p class="line" class:mono={running && !friendly && !!act?.lastTool}>
    {line}{#if running}<span class="caret"></span>{/if}
  </p>

  <div class="bottom">
    {#each chips as c}
      <span class="chip {c.tone ?? ''}">{c.text}</span>
    {/each}
    {#if act && act.delegated > 0}
      <span class="chip sub" title="Subagentes">
        <Glyph kind="sonar" phase={running ? "executing" : "done"} size={13} badge={false} />
        {act.delegated}
      </span>
    {/if}
    <span class="grow"></span>
    {#if !friendly && step.costUsd > 0}
      <span class="meta mono">${step.costUsd.toFixed(3)}</span>
    {/if}
  </div>
  {#if running}<span class="bar"></span>{/if}
</button>

<style>
  .card-step {
    position: absolute;
    width: 180px;
    height: 86px;
    padding: 8px 10px 7px;
    display: flex;
    flex-direction: column;
    gap: 4px;
    text-align: left;
    font: inherit;
    color: var(--text);
    background: var(--surface);
    border: 1px solid var(--line);
    border-left: 3px solid var(--pc);
    border-radius: var(--r);
    box-shadow: var(--shadow-s);
    cursor: pointer;
    overflow: hidden;
    animation: mc-enter .45s var(--ease-out) both;
    transition: border-color .2s, box-shadow .2s, transform .15s;
  }
  .card-step:hover { transform: translateY(-1px); box-shadow: var(--shadow); }
  .card-step.selected { border-color: var(--pc); box-shadow: 0 0 0 3px color-mix(in srgb, var(--pc) 22%, transparent), var(--shadow); }
  .card-step.running { border-color: color-mix(in srgb, var(--pc) 55%, var(--line)); animation: mc-enter .45s var(--ease-out) both, mc-glow 2.2s ease-in-out infinite; }
  .card-step.returned { animation: mc-enter .45s var(--ease-out) both, mc-shake .4s ease-in-out .45s 2; background: color-mix(in srgb, var(--ph-returned) 4%, var(--surface)); }
  .card-step.waiting { background: color-mix(in srgb, var(--ph-validating) 6%, var(--surface)); }

  .top { display: flex; align-items: center; gap: 6px; justify-content: space-between; }
  .top .eyebrow { font-size: 10px; }
  .pill { height: 18px; font-size: 10.5px; padding: 0 7px; flex: none; }

  .line {
    font-size: 12.5px;
    line-height: 1.35;
    color: var(--text-2);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
    min-height: 2.7em;
  }
  .line.mono { font-size: 11px; }
  .caret { display: inline-block; width: 6px; height: 11px; margin-left: 3px; vertical-align: -1px; background: var(--pc); animation: mc-blink 1s steps(2) infinite; }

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
    max-width: 110px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    flex: none;
  }
  .chip.ok { background: var(--ok-soft); color: var(--ok); }
  .chip.bad { background: var(--bad-soft); color: var(--bad); }
  .chip.warn { background: var(--warn-soft); color: var(--warn); }
  .chip.sub { --pc: var(--ph-analyzing); color: var(--ph-analyzing); background: var(--violet-soft); }
  .meta { font-size: 10px; color: var(--text-3); }

  .bar { position: absolute; left: 0; right: 0; bottom: 0; height: 2px; background: linear-gradient(90deg, transparent, var(--pc), transparent); background-size: 50% 100%; background-repeat: no-repeat; animation: bar 1.6s ease-in-out infinite; }
  @keyframes bar { from { background-position: -100% 0; } to { background-position: 200% 0; } }
</style>
