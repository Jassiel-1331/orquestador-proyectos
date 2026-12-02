<script lang="ts">
  let { diff }: { diff: string } = $props();

  type Line = { text: string; kind: "add" | "del" | "hunk" | "file" | "ctx" };
  const lines = $derived<Line[]>(
    diff.split("\n").map((text) => {
      if (text.startsWith("diff --git")) return { text, kind: "file" };
      if (text.startsWith("+++") || text.startsWith("---") || text.startsWith("index ") || text.startsWith("new file")) return { text, kind: "file" };
      if (text.startsWith("@@")) return { text, kind: "hunk" };
      if (text.startsWith("+")) return { text, kind: "add" };
      if (text.startsWith("-")) return { text, kind: "del" };
      return { text, kind: "ctx" };
    })
  );
</script>

{#if diff.trim() === ""}
  <p class="muted">Sin cambios.</p>
{:else}
  <pre class="diff mono">{#each lines as l}<span class={l.kind}>{l.text || " "}</span>
{/each}</pre>
{/if}

<style>
  .diff { margin: 0; padding: 8px 0; overflow: auto; max-height: 520px; background: #fff; border: 1px solid var(--line); border-radius: 8px; line-height: 1.5; }
  span { display: block; padding: 0 12px; white-space: pre; }
  .add { background: #ecfdf5; color: #166534; }
  .del { background: #fef2f2; color: #991b1b; }
  .hunk { color: var(--accent); background: #f8fafc; }
  .file { color: var(--text); font-weight: 600; background: #f5f5f4; }
</style>
