/** Hora local corta. */
export function time(iso: string): string {
  if (!iso) return "";
  return new Date(iso).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });
}

/** "hace 3 min", "hace 2 h"... */
export function ago(iso: string): string {
  if (!iso) return "";
  const s = Math.max(0, (Date.now() - new Date(iso).getTime()) / 1000);
  if (s < 60) return "hace un momento";
  if (s < 3600) return `hace ${Math.floor(s / 60)} min`;
  if (s < 86400) return `hace ${Math.floor(s / 3600)} h`;
  return new Date(iso).toLocaleDateString();
}

/** Duración entre dos instantes (o hasta ahora). */
export function duration(from: string, to?: string, now = Date.now()): string {
  if (!from) return "";
  const s = Math.max(0, ((to ? new Date(to).getTime() : now) - new Date(from).getTime()) / 1000);
  if (s < 60) return `${Math.round(s)} s`;
  const m = Math.floor(s / 60);
  if (m < 60) return `${m} min ${Math.round(s % 60)} s`;
  return `${Math.floor(m / 60)} h ${m % 60} min`;
}

export const usd = (v: number) => (v > 0 ? `US$${v < 0.1 ? v.toFixed(3) : v.toFixed(2)}` : "—");
