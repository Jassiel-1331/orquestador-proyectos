// Deriva, a partir del flujo de eventos, lo que hace cada agente en cada paso:
// sus últimas acciones (en vivo), los subagentes que lanzó y los archivos tocados.
import { payload, type MCEvent } from "./api";
import { toolFriendly } from "./roles";

/** Una acción del agente principal (herramienta o mensaje). */
export type FeedItem = {
  id: string; // toolUseId o id del evento
  text: string;
  friendly: string;
  tool: string;
  at: string;
  done: boolean;
  error: boolean;
};

/** Una acción dentro de un subagente. */
export type SubAction = { id: string; text: string; friendly: string; tool: string; done: boolean };

/** Un subagente lanzado por el agente (herramienta Task/Agent). */
export type SubAgent = {
  id: string; // toolUseId de la delegación
  title: string; // descripción que le dio el agente
  kind: string; // tipo de subagente (Explore, general-purpose…)
  status: "running" | "done" | "error";
  tools: number; // acciones que lleva el subagente
  last: string; // su última acción
  at: string;
  feed: SubAction[]; // sus últimas acciones, en vivo
  result: string; // lo que le devolvió al agente que lo lanzó
};

const SUB_FEED_MAX = 4;

function pushSub(s: SubAgent, item: SubAction) {
  s.feed.push(item);
  if (s.feed.length > SUB_FEED_MAX) s.feed.shift();
}

export type StepActivity = {
  lastText: string;
  lastFriendly: string;
  lastTool: string;
  lastAt: string;
  tools: number;
  delegated: number;
  errors: number;
  files: string[];
  feed: FeedItem[];
  subs: SubAgent[];
};

const EDIT_TOOLS = new Set(["Edit", "Write", "MultiEdit", "NotebookEdit"]);
const FILE_RE = /"(?:file_path|notebook_path)"\s*:\s*"((?:[^"\\]|\\.)+)"/;
const FEED_MAX = 8;

export function baseName(p: string): string {
  const parts = p.replace(/\\\\/g, "\\").split(/[\\/]/);
  return parts[parts.length - 1] || p;
}

function empty(): StepActivity {
  return { lastText: "", lastFriendly: "", lastTool: "", lastAt: "", tools: 0, delegated: 0, errors: 0, files: [], feed: [], subs: [] };
}

/** Lee la descripción y el tipo de una delegación; el input puede venir recortado. */
function subInfo(input: unknown, summary: string): { title: string; kind: string } {
  const raw = String(input ?? "");
  let title = "";
  let kind = "";
  try {
    const j = JSON.parse(raw);
    title = j.description ?? "";
    kind = j.subagent_type ?? "";
  } catch {
    title = /"description"\s*:\s*"((?:[^"\\]|\\.)*)"/.exec(raw)?.[1] ?? "";
    kind = /"subagent_type"\s*:\s*"((?:[^"\\]|\\.)*)"/.exec(raw)?.[1] ?? "";
  }
  if (!title) title = summary.replace(/^(Task|Agent)\s*·\s*/, "");
  return { title: title || "Subagente", kind };
}

function push(a: StepActivity, item: FeedItem) {
  a.feed.push(item);
  if (a.feed.length > FEED_MAX) a.feed.shift();
}

export function buildActivity(events: MCEvent[]): Map<string, StepActivity> {
  const out = new Map<string, StepActivity>();
  for (const e of events) {
    if (!e.stepId) continue;
    let a = out.get(e.stepId);
    if (!a) out.set(e.stepId, (a = empty()));
    const p = payload(e);
    const parent = String(p.parentToolUseId ?? "");
    const sub = parent ? a.subs.find((s) => s.id === parent) : undefined;

    switch (e.type) {
      case "tool.started":
      case "agent.delegated": {
        const tool = String(p.tool ?? "");
        const tid = String(p.toolUseId ?? "") || `e${e.id}`;
        a.tools++;
        if (EDIT_TOOLS.has(tool)) {
          const m = FILE_RE.exec(String(p.input ?? ""));
          if (m) {
            const f = baseName(m[1]);
            if (!a.files.includes(f)) a.files.push(f);
          }
        }
        // Acción dentro de un subagente: se cuenta en su nodo, no en el agente principal.
        if (sub) {
          sub.tools++;
          sub.last = e.summary;
          sub.at = e.at;
          pushSub(sub, { id: tid, text: e.summary, friendly: toolFriendly(tool, p.input), tool, done: false });
          break;
        }
        if (e.type === "agent.delegated") {
          a.delegated++;
          const info = subInfo(p.input, e.summary);
          a.subs.push({ id: tid, title: info.title, kind: info.kind, status: "running", tools: 0, last: "", at: e.at, feed: [], result: "" });
        }
        a.lastText = e.summary;
        a.lastFriendly = e.type === "agent.delegated" ? "Pide ayuda a un subagente" : toolFriendly(tool, p.input);
        a.lastTool = tool;
        a.lastAt = e.at;
        push(a, { id: tid, text: e.summary, friendly: a.lastFriendly, tool, at: e.at, done: false, error: false });
        break;
      }
      case "agent.message":
        if (sub) {
          sub.last = e.summary;
          sub.at = e.at;
          pushSub(sub, { id: `e${e.id}`, text: e.summary, friendly: e.summary, tool: "", done: true });
          break;
        }
        a.lastText = e.summary;
        a.lastFriendly = "Explicando lo que hace";
        a.lastTool = "";
        a.lastAt = e.at;
        push(a, { id: `e${e.id}`, text: e.summary, friendly: "Explica lo que hace", tool: "", at: e.at, done: true, error: false });
        break;
      case "tool.finished": {
        const tid = String(p.toolUseId ?? "");
        if (p.isError) a.errors++;
        const s = a.subs.find((x) => x.id === tid);
        if (s) {
          s.status = p.isError ? "error" : "done";
          s.result = String(p.result ?? "") || (p.isError ? e.summary : "");
          for (const f of s.feed) f.done = true;
        }
        // Acción terminada dentro de un subagente.
        const sf = sub?.feed.find((x) => x.id === tid);
        if (sf) sf.done = true;
        const f = a.feed.find((x) => x.id === tid);
        if (f) {
          f.done = true;
          f.error = !!p.isError;
        }
        break;
      }
      case "agent.finished":
        // Si el agente terminó, ningún subagente sigue en marcha.
        for (const s of a.subs) {
          if (s.status === "running") s.status = "done";
          for (const f of s.feed) f.done = true;
        }
        for (const f of a.feed) f.done = true;
        break;
      case "test.started":
        a.lastText = e.summary;
        a.lastFriendly = "Ejecutando las pruebas";
        a.lastAt = e.at;
        push(a, { id: `e${e.id}`, text: e.summary, friendly: "Ejecuta las pruebas", tool: "Bash", at: e.at, done: false, error: false });
        break;
      case "test.finished":
        for (const f of a.feed) f.done = true;
        break;
    }
  }
  return out;
}
