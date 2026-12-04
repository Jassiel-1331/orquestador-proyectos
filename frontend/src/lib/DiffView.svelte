<script lang="ts">
  let { diff }: { diff: string } = $props();

  type Line = { text: string; kind: "add" | "del" | "hunk" | "file" | "meta" | "ctx" };
  const lines = $derived<Line[]>(
    diff.split("\n").map((text) => {
      if (text.startsWith("diff --git")) return { text: text.replace(/^diff --git a\/(.*?) b\/.*$/, "$1"), kind: "file" };
      if (text.startsWith("+++") || text.startsWith("---") || text.startsWith("index ") || text.startsWith("new file") || text.startsWith("deleted file"))
        return { text, kind: "meta" };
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
  <pre class="diff">{#each lines as l}{#if l.kind !== "meta"}<span class={l.kind}>{l.text || " "}</span>{/if}{/each}</pre>
{/if}

<style>
  .diff {
    margin: 0;
    padding: 0 0 6px;
    overflow: auto;
    background: var(--surface);
    border: 1px solid var(--line);
    border-radius: var(--r);
    font-family: var(--font-mono);
    font-size: 11.5px;
    line-height: 1.55;
    user-select: text;
  }
  span { display: block; padding: 0 12px; white-space: pre; }
  .add { background: color-mix(in srgb, var(--ok) 12%, transparent); color: var(--ok); }
  .del { background: color-mix(in srgb, var(--bad) 10%, transparent); color: var(--bad); }
  .hunk { color: var(--violet); background: var(--surface-2); padding-top: 2px; padding-bottom: 2px; }
  .file { position: sticky; top: 0; color: var(--text); font-weight: 650; background: var(--surface-3); padding-top: 6px; padding-bottom: 6px; border-bottom: 1px solid var(--line); }
</style>
