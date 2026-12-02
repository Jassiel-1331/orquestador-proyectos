export type Tone = "neutral" | "info" | "warn" | "ok" | "bad" | "violet";

const TASK: Record<string, [string, Tone]> = {
  pendiente: ["Pendiente", "neutral"],
  ejecutando: ["En curso", "info"],
  revision: ["Para revisar", "violet"],
  fallida: ["Falló", "bad"],
  completada: ["Entregada", "ok"],
};

const RUN: Record<string, [string, Tone]> = {
  ejecutando: ["Implementando", "info"],
  probando: ["Probando", "warn"],
  revision: ["Para revisar", "violet"],
  fallida: ["Falló", "bad"],
  aprobada: ["Aprobada", "ok"],
  devuelta: ["Devuelta", "neutral"],
  descartada: ["Descartada", "neutral"],
  cancelada: ["Cancelada", "neutral"],
  interrumpida: ["Interrumpida", "bad"],
};

export const taskStatus = (s: string): [string, Tone] => TASK[s] ?? [s, "neutral"];
export const runStatus = (s: string): [string, Tone] => RUN[s] ?? [s, "neutral"];

export const STAGES = [
  { id: "implementacion", label: "Implementación" },
  { id: "pruebas", label: "Pruebas" },
  { id: "revision", label: "Revisión" },
  { id: "entregada", label: "Entregada" },
];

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

/** Icono corto por tipo de evento. */
export function eventIcon(type: string): string {
  if (type.startsWith("tool.started")) return "›";
  if (type === "tool.finished") return "✓";
  if (type === "agent.message") return "💬";
  if (type === "agent.delegated") return "↳";
  if (type.startsWith("test.")) return "⚑";
  if (type === "agent.limits") return "◔";
  if (type.endsWith("failed") || type.endsWith("interrupted")) return "✕";
  return "•";
}
