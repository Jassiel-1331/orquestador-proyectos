<!-- Iconos de línea (SVG en línea, sin dependencias externas). -->
<script lang="ts">
  let { name, size = 16 }: { name: string; size?: number } = $props();

  const P: Record<string, string> = {
    plus: "M12 5v14M5 12h14",
    sun: "M12 4V2M12 22v-2M4 12H2M22 12h-2M5.6 5.6 4.2 4.2M19.8 19.8l-1.4-1.4M5.6 18.4l-1.4 1.4M19.8 4.2l-1.4 1.4M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8z",
    moon: "M20 14.5A8 8 0 1 1 9.5 4a6.5 6.5 0 0 0 10.5 10.5z",
    smile: "M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18zM8.5 14.5s1.3 1.8 3.5 1.8 3.5-1.8 3.5-1.8M9 9.5h.01M15 9.5h.01",
    settings: "M4 7h10M18 7h2M4 17h4M12 17h8M16 5v4M10 15v4",
    play: "M7 4.5v15l12-7.5z",
    stop: "M7 7h10v10H7z",
    check: "M5 12.5l4.5 4.5L19 7.5",
    undo: "M9 14 4 9l5-5M4 9h10.5a5.5 5.5 0 0 1 0 11H11",
    trash: "M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3",
    folder: "M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z",
    branch: "M6 3v12M18 9a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM6 21a3 3 0 1 0 0-6 3 3 0 0 0 0 6zM18 9a9 9 0 0 1-9 9",
    file: "M14 3H6v18h12V7zM14 3v4h4",
    x: "M6 6l12 12M18 6 6 18",
    pin: "M9 4h6M10 4v6l-3 4h10l-3-4V4M12 14v6",
    unpin: "M9 4h6M10 4v6l-3 4h10l-3-4V4M12 14v6M4 4l16 16",
    panel: "M4 5h16v14H4zM15 5v14",
    merge: "M6 3v18M6 9a9 9 0 0 0 9 9h3M18 21a3 3 0 1 0 0-6",
    clock: "M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18zM12 7v5l3 2",
    back: "M15 18l-6-6 6-6",
    home: "M4 11l8-7 8 7M6 9.5V20h12V9.5",
    edit: "M4 20h4L19 9l-4-4L4 16zM13.5 6.5l4 4",
    terminal: "M4 6l5 6-5 6M12 18h8",
    spark: "M12 3v4M12 17v4M3 12h4M17 12h4M6 6l2.5 2.5M15.5 15.5 18 18M6 18l2.5-2.5M15.5 8.5 18 6",
  };
</script>

<svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
  <path d={P[name] ?? ""} />
</svg>

<style>
  svg { flex: none; display: block; }
</style>
