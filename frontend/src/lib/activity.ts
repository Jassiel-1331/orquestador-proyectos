// Deriva, a partir del flujo de eventos, lo que hace cada agente en cada paso:
// última acción, herramientas usadas, subagentes y archivos tocados.
import { payload, type MCEvent } from "./api";
import { toolFriendly } from "./roles";

export type StepActivity = {
  lastText: string;
  lastFriendly: string;
  lastTool: string;
  lastAt: string;
  tools: number;
  delegated: number;
  errors: number;
  files: string[];
};

const EDIT_TOOLS = new Set(["Edit", "Write", "MultiEdit", "NotebookEdit"]);
const FILE_RE = /"(?:file_path|notebook_path)"\s*:\s*"((?:[^"\\]|\\.)+)"/;

export function baseName(p: string): string {
  const parts = p.replace(/\\\\/g, "\\").split(/[\\/]/);
  return parts[parts.length - 1] || p;
}

function empty(): StepActivity {
  return { lastText: "", lastFriendly: "", lastTool: "", lastAt: "", tools: 0, delegated: 0, errors: 0, files: [] };
}

export function buildActivity(events: MCEvent[]): Map<string, StepActivity> {
  const out = new Map<string, StepActivity>();
  for (const e of events) {
    if (!e.stepId) continue;
    let a = out.get(e.stepId);
    if (!a) out.set(e.stepId, (a = empty()));
    const p = payload(e);
    switch (e.type) {
      case "tool.started":
      case "agent.delegated": {
        const tool = String(p.tool ?? "");
        a.tools++;
        if (e.type === "agent.delegated") a.delegated++;
        a.lastText = e.summary;
        a.lastFriendly = toolFriendly(tool);
        a.lastTool = tool;
        a.lastAt = e.at;
        if (EDIT_TOOLS.has(tool)) {
          const m = FILE_RE.exec(String(p.input ?? ""));
          if (m) {
            const f = baseName(m[1]);
            if (!a.files.includes(f)) a.files.push(f);
          }
        }
        break;
      }
      case "agent.message":
        if (!p.parentToolUseId) {
          a.lastText = e.summary;
          a.lastFriendly = "Explicando lo que hace";
          a.lastTool = "";
          a.lastAt = e.at;
        }
        break;
      case "tool.finished":
        if (p.isError) a.errors++;
        break;
      case "test.started":
        a.lastText = e.summary;
        a.lastFriendly = "Ejecutando las pruebas";
        a.lastAt = e.at;
        break;
    }
  }
  return out;
}
