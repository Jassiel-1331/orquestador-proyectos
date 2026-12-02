// Acceso al núcleo Go. Toda la lógica vive en el backend; aquí solo se llama.
import { Events } from "@wailsio/runtime";
import { MissionService } from "../../bindings/missioncontrol";
import type { Event as MCEvent, Project, ProjectSummary, Run, Task } from "../../bindings/missioncontrol/internal/store";

export const api = MissionService;
export type { MCEvent, Project, ProjectSummary, Run, Task };

export type Changed = { projectId: string; taskId: string; runId: string };

/** Escucha eventos nuevos de cualquier ejecución. Devuelve la función para dejar de escuchar. */
export function onEvent(fn: (e: MCEvent) => void): () => void {
  return Events.On("mc:event", (ev: any) => fn(ev.data as MCEvent));
}

/** Escucha cambios de estado (tareas/ejecuciones). */
export function onChanged(fn: (c: Changed) => void): () => void {
  return Events.On("mc:changed", (ev: any) => fn(ev.data as Changed));
}

/** Convierte un error de Wails en un mensaje legible. */
export function errMsg(e: unknown): string {
  if (e instanceof Error) return e.message;
  if (typeof e === "string") return e;
  try {
    const anyE = e as any;
    return anyE?.message ?? JSON.stringify(e);
  } catch {
    return String(e);
  }
}
