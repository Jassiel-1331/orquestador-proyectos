// Vocabulario visual del equipo: roles, fases y traducciones al modo sencillo.
import type { Step } from "./api";

export type Phase = "queued" | "analyzing" | "executing" | "validating" | "returned" | "done";
export type RoleId = "plan" | "implement" | "test" | "review" | "human";
export type GlyphKind = "constellation" | "gears" | "ring" | "radar" | "trajectory" | "sonar" | "orb" | "pulse";

export const ROLE_ORDER: RoleId[] = ["plan", "implement", "test", "review", "human"];

type Role = { name: string; friendly: string; glyph: GlyphKind; desc: string; friendlyDesc: string };

export const ROLES: Record<RoleId, Role> = {
  plan: {
    name: "Planificador", friendly: "Planifica", glyph: "constellation",
    desc: "Explora el repositorio en solo lectura y propone un plan.",
    friendlyDesc: "Lee el proyecto y piensa cómo resolver la tarea.",
  },
  implement: {
    name: "Programador", friendly: "Programa", glyph: "gears",
    desc: "Edita el código en un worktree aislado; continúa su sesión en cada corrección.",
    friendlyDesc: "Escribe los cambios en una copia aparte de tu proyecto.",
  },
  test: {
    name: "Pruebas", friendly: "Prueba", glyph: "ring",
    desc: "Ejecuta el comando de pruebas del proyecto. Si falla, devuelve el trabajo.",
    friendlyDesc: "Comprueba que todo siga funcionando.",
  },
  review: {
    name: "Revisor", friendly: "Revisa", glyph: "radar",
    desc: "Lee el diff frente a la tarea y aprueba o pide cambios concretos.",
    friendlyDesc: "Otro agente revisa el trabajo con ojo crítico.",
  },
  human: {
    name: "Tú", friendly: "Tú decides", glyph: "trajectory",
    desc: "Apruebas y fusionas, devuelves con comentarios o descartas.",
    friendlyDesc: "Revisas el resultado y decides si se queda.",
  },
};

export const roleName = (r: string, friendly: boolean) => {
  const x = ROLES[r as RoleId];
  return x ? (friendly ? x.friendly : x.name) : r;
};

export const PHASES: Record<Phase, string> = {
  queued: "En cola",
  analyzing: "Analizando",
  executing: "Ejecutando",
  validating: "Validando",
  returned: "Devuelto",
  done: "Completado",
};

/** Fase visual de un paso según su rol y estado. */
export function stepPhase(s: Pick<Step, "role" | "status">): Phase {
  switch (s.status) {
    case "running":
      if (s.role === "plan" || s.role === "review") return "analyzing";
      if (s.role === "test") return "validating";
      return "executing";
    case "waiting":
      return "validating";
    case "ok":
    case "warn":
      return "done";
    case "returned":
    case "failed":
      return "returned";
    default:
      return "queued";
  }
}

const STEP_LABEL: Record<string, [string, string]> = {
  running: ["Trabajando", "Trabajando…"],
  ok: ["Listo", "¡Listo!"],
  warn: ["Con avisos", "Listo, con avisos"],
  returned: ["Devuelto", "Lo devolvió"],
  failed: ["Falló", "Algo salió mal"],
  waiting: ["Esperándote", "Te toca a ti"],
  canceled: ["Cancelado", "Cancelado"],
  interrupted: ["Interrumpido", "Se interrumpió"],
};
export const stepLabel = (status: string, friendly: boolean) =>
  (STEP_LABEL[status] ?? [status, status])[friendly ? 1 : 0];

/** Estado de tarea → fase (para indicadores compactos). */
export function taskPhase(status: string): Phase {
  return ({ ejecutando: "executing", revision: "validating", fallida: "returned", completada: "done" } as Record<string, Phase>)[status] ?? "queued";
}

const TASK_LABEL: Record<string, [string, string]> = {
  pendiente: ["Pendiente", "Por empezar"],
  ejecutando: ["En curso", "El equipo trabaja"],
  revision: ["Para revisar", "Te toca revisar"],
  fallida: ["Falló", "Necesita ayuda"],
  completada: ["Entregada", "Terminada"],
};
export const taskLabel = (s: string, friendly: boolean) => (TASK_LABEL[s] ?? [s, s])[friendly ? 1 : 0];

const RUN_LABEL: Record<string, string> = {
  ejecutando: "En curso", revision: "Para revisar", fallida: "Falló", aprobada: "Aprobada",
  descartada: "Descartada", cancelada: "Cancelada", interrumpida: "Interrumpida",
};
export const runLabel = (s: string) => RUN_LABEL[s] ?? s;

/** Herramientas de Claude Code → lenguaje sencillo. */
const TOOL_FRIENDLY: Record<string, string> = {
  Read: "Leyendo archivos",
  Edit: "Escribiendo código",
  MultiEdit: "Escribiendo código",
  Write: "Escribiendo código",
  NotebookEdit: "Escribiendo código",
  Bash: "Ejecutando comandos",
  PowerShell: "Ejecutando comandos",
  Grep: "Buscando en el proyecto",
  Glob: "Buscando en el proyecto",
  LS: "Mirando carpetas",
  Task: "Pidiendo ayuda a un subagente",
  Agent: "Pidiendo ayuda a un subagente",
  WebFetch: "Consultando la web",
  WebSearch: "Consultando la web",
  TodoWrite: "Organizando pendientes",
  StructuredOutput: "Entregando resultado",
};
/** Nombre legible de una skill ("mc-catalogo:frontend-design" → "frontend-design"). */
export const skillName = (s: string) => s.split(":").pop() || s;

/** Skill pedida en el input (JSON, quizá recortado) de la herramienta Skill. */
export const skillOf = (input: unknown) => /"skill"\s*:\s*"([^"]+)"/.exec(String(input ?? ""))?.[1] ?? "";

export const toolFriendly = (tool: string, input?: unknown) => {
  if (tool !== "Skill") return TOOL_FRIENDLY[tool] ?? "Trabajando";
  const s = skillOf(input);
  return s ? `Sigue la guía «${skillName(s)}»` : "Consulta una guía (skill)";
};
