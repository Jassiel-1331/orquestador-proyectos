<script lang="ts">
  import { STAGES } from "./format";
  import type { Run } from "./api";

  // Muestra en qué etapa está la ejecución y dónde falló, si falló.
  let { run }: { run: Run } = $props();

  const failed = $derived(["fallida", "cancelada", "interrumpida"].includes(run.status));
  const current = $derived(STAGES.findIndex((s) => s.id === run.stage));
  const active = $derived(run.status === "ejecutando" || run.status === "probando");

  function state(i: number): "done" | "current" | "failed" | "todo" {
    if (run.status === "aprobada") return "done";
    if (i < current) return "done";
    if (i === current) return failed ? "failed" : "current";
    return "todo";
  }
</script>

<ol class="stepper">
  {#each STAGES as s, i}
    {@const st = state(i)}
    <li class={st} class:active={active && st === "current"}>
      <span class="dot">{st === "done" ? "✓" : st === "failed" ? "✕" : i + 1}</span>
      <span class="lbl">{s.label}</span>
    </li>
  {/each}
</ol>

<style>
  .stepper { display: flex; list-style: none; margin: 0; padding: 0; gap: 0; }
  li { flex: 1; display: flex; align-items: center; gap: 8px; position: relative; color: var(--muted); font-size: 13px; }
  li:not(:last-child)::after {
    content: ""; flex: 1; height: 2px; background: var(--line); margin: 0 10px;
  }
  li.done:not(:last-child)::after { background: var(--ok); }
  .dot {
    width: 24px; height: 24px; border-radius: 50%; display: grid; place-items: center; flex: none;
    font-size: 12px; font-weight: 700; border: 2px solid var(--line-strong); background: #fff;
  }
  .done .dot { border-color: var(--ok); background: var(--ok); color: #fff; }
  .done { color: var(--text); }
  .current .dot { border-color: var(--accent); color: var(--accent); }
  .current { color: var(--text); font-weight: 600; }
  .failed .dot { border-color: var(--bad); background: var(--bad); color: #fff; }
  .failed { color: var(--bad); font-weight: 600; }
  .active .dot { animation: ring 1.6s ease-out infinite; }
  @keyframes ring { 0% { box-shadow: 0 0 0 0 rgba(37, 99, 235, .45); } 100% { box-shadow: 0 0 0 9px rgba(37, 99, 235, 0); } }
  .lbl { white-space: nowrap; }
</style>
