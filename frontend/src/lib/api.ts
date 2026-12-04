// Acceso al núcleo Go. Toda la lógica vive en el backend; aquí solo se llama.
// En `vite dev` con ?demo se usa un backend simulado para diseñar sin Wails.
import { Events } from "@wailsio/runtime";
import * as Service from "../../bindings/missioncontrol/missionservice";
import type {
  Event as MCEvent,
  Project,
  ProjectSummary,
  Run,
  Step,
  Task,
} from "../../bindings/missioncontrol/internal/store";

export type { MCEvent, Project, ProjectSummary, Run, Step, Task };
export type Changed = { projectId: string; taskId: string; runId: string };

type Bus = {
  onEvent: (fn: (e: MCEvent) => void) => () => void;
  onChanged: (fn: (c: Changed) => void) => () => void;
};

let impl: typeof Service = Service;
let bus: Bus = {
  onEvent: (fn) => Events.On("mc:event", (ev: any) => fn(ev.data as MCEvent)),
  onChanged: (fn) => Events.On("mc:changed", (ev: any) => fn(ev.data as Changed)),
};

export let demo = false;

/** Elige el backend real o el simulado. Se llama una vez antes de montar la app. */
export async function setupApi() {
  if (import.meta.env.DEV && new URLSearchParams(location.search).has("demo")) {
    const m = await import("./demo");
    impl = m.service as unknown as typeof Service;
    bus = m.bus;
    demo = true;
  }
}

export const api: typeof Service = new Proxy({} as typeof Service, {
  get: (_, k) => (impl as any)[k],
});

/** Escucha eventos nuevos de cualquier ejecución. Devuelve la función para dejar de escuchar. */
export const onEvent = (fn: (e: MCEvent) => void) => bus.onEvent(fn);
/** Escucha cambios de estado (proyectos/tareas/ejecuciones). */
export const onChanged = (fn: (c: Changed) => void) => bus.onChanged(fn);

/** Convierte un error de Wails en un mensaje legible. */
export function errMsg(e: unknown): string {
  if (e instanceof Error) return e.message;
  if (typeof e === "string") return e;
  const anyE = e as any;
  return anyE?.message ?? String(e);
}

/** El payload llega como objeto JSON (o, por si acaso, como texto). */
export function payload(e: MCEvent): Record<string, any> {
  const p = e.payload as any;
  if (!p) return {};
  if (typeof p === "string") {
    try {
      return JSON.parse(p);
    } catch {
      return {};
    }
  }
  return p;
}

/** Detalle estructurado de un paso (ver runner.Detail). */
export type Detail = {
  reason?: string;
  from?: string;
  result?: string;
  plan?: { resumen: string; pasos: string[]; archivos: string[]; riesgos: string[] };
  review?: { veredicto: string; resumen: string; hallazgos: { severidad: string; detalle: string }[] };
  command?: string;
  exitCode?: number;
  output?: string;
  files?: string[];
  diffStat?: string;
  error?: string;
  note?: string;
};

export function detail(s: Step): Detail {
  const d = s.detail as any;
  if (!d) return {};
  if (typeof d === "string") {
    try {
      return JSON.parse(d);
    } catch {
      return {};
    }
  }
  return d;
}
