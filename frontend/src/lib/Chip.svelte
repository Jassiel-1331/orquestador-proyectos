<script lang="ts">
  import type { Tone } from "./format";
  let { label, tone = "neutral" }: { label: string; tone?: Tone } = $props();
</script>

<span class="chip {tone}">{label}</span>

<style>
  .chip {
    display: inline-flex; align-items: center; gap: 6px; white-space: nowrap;
    font-size: 12px; font-weight: 600; padding: 2px 9px; border-radius: 999px;
    border: 1px solid transparent;
  }
  .chip::before { content: ""; width: 6px; height: 6px; border-radius: 50%; background: currentColor; }
  .neutral { background: #f5f5f4; color: #57534e; border-color: #e7e5e4; }
  .info { background: var(--accent-soft); color: var(--accent); }
  .warn { background: var(--warn-soft); color: var(--warn); }
  .ok { background: var(--ok-soft); color: var(--ok); }
  .bad { background: var(--bad-soft); color: var(--bad); }
  .violet { background: var(--violet-soft); color: var(--violet); }
  .info::before, .warn::before { animation: pulse 1.4s ease-in-out infinite; }
  @keyframes pulse { 50% { opacity: .25; } }
</style>
