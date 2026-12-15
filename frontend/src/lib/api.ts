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
import type { Status as PreviewStatus } from "../../bindings/missioncontrol/internal/preview";
import type { Detection } from "../../bindings/missioncontrol/internal/projectx";
import type { RepoInfo } from "../../bindings/missioncontrol";
import type { Inventory, Skill } from "../../bindings/missioncontrol/internal/skills";

export type { Detection, Inventory, MCEvent, Skill, PreviewStatus, Project, ProjectSummary, RepoInfo, Run, Step, Task };
export type PreviewLine = { key: string; text: string };
export type Changed = { projectId: string; taskId: string; runId: string };

type Bus = {
  onEvent: (fn: (e: MCEvent) => void) => () => void;
  onChanged: (fn: (c: Changed) => void) => () => void;
  onPreview: (fn: (s: PreviewStatus) => void) => () => void;
  onPreviewLine: (fn: (l: PreviewLine) => void) => () => void;
};

let impl: typeof Service = Service;
let bus: Bus = {
  onEvent: (fn) => Events.On("mc:event", (ev: any) => fn(ev.data as MCEvent)),
  onChanged: (fn) => Events.On("mc:changed", (ev: any) => fn(ev.data as Changed)),
  onPreview: (fn) => Events.On("mc:preview", (ev: any) => fn(ev.data as PreviewStatus)),
  onPreviewLine: (fn) => Events.On("mc:preview-line", (ev: any) => fn(ev.data as PreviewLine)),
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
/** Estado de lo que se levantó (proyecto o worktree de una ejecución). */
export const onPreview = (fn: (s: PreviewStatus) => void) => bus.onPreview(fn);
/** Línea nueva de salida de lo que se levantó. */
export const onPreviewLine = (fn: (l: PreviewLine) => void) => bus.onPreviewLine(fn);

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
  plan?: { resumen: string; pasos: string[]; archivos: string[]; riesgos: string[]; skills?: { nombre: string; motivo: string; fuente?: string }[] };
  review?: { veredicto: string; resumen: string; hallazgos: { severidad: string; detalle: string }[] };
  command?: string;
  exitCode?: number;
  output?: string;
  files?: string[];
  diffStat?: string;
  error?: string;
  note?: string;
  denied?: string[];
  merge?: {
    repo: string;
    branch: string;
    commit: string;
    work: string;
    added: number;
    deleted: number;
    files: { path: string; status: string; added: number; deleted: number; binary: boolean }[];
  };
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
