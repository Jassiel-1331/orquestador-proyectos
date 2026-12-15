// Backend simulado para diseñar la interfaz sin Wails (solo en `vite dev` con ?demo).
// Reproduce el flujo real del equipo: planificar → programar → probar → revisar → tú,
// con devoluciones automáticas. No se incluye en la compilación de producción.
import type { Changed, MCEvent, PreviewLine, PreviewStatus, Project, ProjectSummary, Run, Step, Task } from "./api";

type Listener<T> = (v: T) => void;
const evL = new Set<Listener<MCEvent>>();
const chL = new Set<Listener<Changed>>();
const psL = new Set<Listener<PreviewStatus>>();
const plL = new Set<Listener<PreviewLine>>();
const previews = new Map<string, PreviewStatus>();

export const bus = {
  onEvent: (fn: Listener<MCEvent>) => (evL.add(fn), () => evL.delete(fn)),
  onChanged: (fn: Listener<Changed>) => (chL.add(fn), () => chL.delete(fn)),
  onPreview: (fn: Listener<PreviewStatus>) => (psL.add(fn), () => psL.delete(fn)),
  onPreviewLine: (fn: Listener<PreviewLine>) => (plL.add(fn), () => plL.delete(fn)),
};

let clock = 0; // desfase del reloj virtual para la historia precargada
const now = () => new Date(Date.now() + clock).toISOString();
let seq = 1;
const id = () => Math.random().toString(16).slice(2, 10);

const projects: Project[] = [];
const tasks: Task[] = [];
const runs: Run[] = [];
const steps: Step[] = [];
const events: MCEvent[] = [];

function changed(r: { projectId: string; taskId: string; id?: string }) {
  const c = { projectId: r.projectId, taskId: r.taskId, runId: r.id ?? "" };
  chL.forEach((f) => f(c));
}
function emit(run: Run, stepId: string, type: string, summary: string, payload: any = null) {
  const e = { id: seq++, runId: run.id, stepId, taskId: run.taskId, type, at: now(), summary, payload } as MCEvent;
  events.push(e);
  evL.forEach((f) => f(e));
}
function setTask(tid: string, status: string) {
  const t = tasks.find((x) => x.id === tid)!;
  t.status = status;
  t.updatedAt = now();
}

// ---------- guion ----------
type Op =
  | { wait: number }
  | { open: string; title: string; reason?: string; from?: string }
  | { tool: string; summary: string; input?: any; inner?: string[]; returns?: string }
  | { say: string }
  | { ev: string; summary: string; payload?: any }
  | { close: string; summary: string; detail?: any; cost?: number; turns?: number }
  | { handoff: string; back?: boolean }
  | { finish: true };

const FILES = ["src/components/ThemeToggle.svelte", "src/lib/theme.ts", "src/routes/settings/+page.svelte"];

function firstPass(withPlan: boolean): Op[] {
  const ops: Op[] = [];
  if (withPlan) {
    ops.push(
      { handoff: "Tarea → planificador" },
      { open: "plan", title: "Plan" },
      { wait: 700 }, { tool: "Glob", summary: "Glob · src/**/*.svelte" },
      { wait: 600 }, { tool: "Task", summary: "Task · Mapa de componentes y rutas",
        input: { description: "Mapa de componentes y rutas", subagent_type: "Explore" },
        inner: ["Glob · src/routes/**", "Read · src/routes/+layout.svelte", "Grep · import .* from", "Read · src/lib/stores.ts"],
        returns: "3 rutas (/, /ajustes, /tareas). El layout carga stores.ts; Ajustes es el lugar natural para el interruptor." },
      { wait: 300 }, { tool: "Task", summary: "Task · Estilos y variables de tema",
        input: { description: "Estilos y variables de tema", subagent_type: "Explore" },
        inner: ["Grep · --color-", "Read · src/app.css", "Grep · prefers-color-scheme"],
        returns: "Los colores viven en app.css como --color-*; no hay tema oscuro ni uso de prefers-color-scheme." },
      { wait: 1900 }, { tool: "Read", summary: "Read · src/routes/settings/+page.svelte" },
      { wait: 800 }, { tool: "Grep", summary: "Grep · prefers-color-scheme" },
      { wait: 900 }, { tool: "Read", summary: "Read · src/app.css" },
      { wait: 700 }, { tool: "StructuredOutput", summary: "StructuredOutput" },
      { wait: 300 }, { ev: "skills.selected", summary: "Skills para el programador: frontend-design:frontend-design" },
      { wait: 600 },
      { close: "ok", summary: "Plan listo", cost: 0.012, turns: 6, detail: { plan: {
        resumen: "Añadir un interruptor de tema en Ajustes que persista la preferencia y respete el tema del sistema.",
        pasos: ["Crear src/lib/theme.ts con lectura/escritura en localStorage", "Componente ThemeToggle accesible (role=switch)", "Insertarlo en la página de ajustes", "Variables CSS para ambos temas"],
        archivos: FILES, riesgos: ["Parpadeo del tema al cargar si se aplica tarde"],
        skills: [{ nombre: "frontend-design:frontend-design", motivo: "La tarea es de interfaz: seguir sus pautas de diseño para el interruptor y los dos temas.", fuente: "catalogo" }] } } },
      { handoff: "Planificador → programador" },
    );
  } else ops.push({ handoff: "Tarea → programador" });
  ops.push(
    { open: "implement", title: "Programación" },
    ...(withPlan
      ? [{ ev: "skills.loaded", summary: "Sigue las skills: mc-catalogo:frontend-design" } as Op, { wait: 600 } as Op,
         { tool: "Skill", summary: "Skill · mc-catalogo:frontend-design", input: { skill: "mc-catalogo:frontend-design" } } as Op]
      : []),
    { wait: 800 }, { say: "Voy a crear el módulo de tema y luego el componente." },
    { wait: 900 }, { tool: "Read", summary: "Read · src/app.css" },
    { wait: 1000 }, { tool: "Write", summary: "Write · src/lib/theme.ts", input: { file_path: "C:\\repo\\src\\lib\\theme.ts" } },
    { wait: 900 }, { say: "Base lista. Lanzo tres subagentes en paralelo para revisar los componentes." },
    { wait: 500 }, { tool: "Task", summary: "Task · Buscar colores fijos en componentes",
      input: { description: "Buscar colores fijos en componentes", subagent_type: "general-purpose" },
      inner: ["Grep · #[0-9a-f]{6}", "Read · src/components/Header.svelte", "Read · src/components/Card.svelte"],
      returns: "Header.svelte y Card.svelte usan #1f2937 y #ffffff fijos; deben pasar a var(--color-*)." },
    { wait: 250 }, { tool: "Task", summary: "Task · Revisar accesibilidad del interruptor",
      input: { description: "Revisar accesibilidad del interruptor", subagent_type: "general-purpose" },
      inner: ["Read · src/components/ThemeToggle.svelte", "Grep · aria-", "Grep · role=\"switch\""],
      returns: "Falta aria-checked y un nombre accesible; el foco no se ve en modo oscuro." },
    { wait: 250 }, { tool: "Task", summary: "Task · Pruebas para theme.ts",
      input: { description: "Pruebas para theme.ts", subagent_type: "general-purpose" },
      inner: ["Read · src/lib/theme.ts", "Glob · src/**/*.test.ts", "Write · src/lib/theme.test.ts", "Read · package.json"],
      returns: "Escribí theme.test.ts con 4 casos: guardado, sin preferencia, sistema oscuro y cambio en vivo." },
    { wait: 3600 }, { tool: "Write", summary: "Write · src/components/ThemeToggle.svelte", input: { file_path: "C:\\repo\\src\\components\\ThemeToggle.svelte" } },
    { wait: 1000 }, { tool: "Edit", summary: "Edit · src/routes/settings/+page.svelte", input: { file_path: "C:\\repo\\src\\routes\\settings\\+page.svelte" } },
    { wait: 800 },
    { close: "ok", summary: "3 archivo(s) con cambios", cost: 0.046, turns: 14, detail: { files: FILES, result: "Creé theme.ts (persistencia + tema del sistema), el componente ThemeToggle y lo añadí a Ajustes." } },
    { handoff: "Programador → pruebas" },
    { open: "test", title: "Pruebas" },
    { wait: 1600 },
    { close: "returned", summary: "Fallan las pruebas · devuelto al programador", detail: { command: "npm test", exitCode: 1,
      output: "FAIL src/lib/theme.test.ts\n  ✕ usa el tema del sistema si no hay preferencia (12 ms)\n\n  Expected: \"dark\"\n  Received: undefined\n\nTests: 1 failed, 11 passed, 12 total" } },
    { handoff: "Pruebas → programador: hay pruebas que fallan", back: true },
    { open: "implement", title: "Corrección", reason: "La prueba «usa el tema del sistema si no hay preferencia» falla: Expected \"dark\", Received undefined.", from: "test" },
    { wait: 900 }, { tool: "Read", summary: "Read · src/lib/theme.test.ts" },
    { wait: 1000 }, { tool: "Edit", summary: "Edit · src/lib/theme.ts", input: { file_path: "C:\\repo\\src\\lib\\theme.ts" } },
    { wait: 700 },
    { close: "ok", summary: "3 archivo(s) con cambios", cost: 0.018, turns: 5, detail: { files: FILES, result: "initialTheme() ahora devuelve el tema del sistema cuando no hay preferencia guardada." } },
    { handoff: "Programador → pruebas" },
    { open: "test", title: "Pruebas" },
    { wait: 1400 },
    { close: "ok", summary: "Pruebas aprobadas", detail: { command: "npm test", exitCode: 0, output: "Tests: 12 passed, 12 total" } },
  );
  return ops;
}

function reviewLoop(withReview: boolean, bounce: boolean): Op[] {
  if (!withReview) return [{ finish: true }];
  const ops: Op[] = [
    { handoff: "Programador → revisor" },
    { open: "review", title: "Revisión" },
    { wait: 900 }, { tool: "Read", summary: "Read · src/components/ThemeToggle.svelte" },
    { wait: 1000 }, { tool: "Read", summary: "Read · src/lib/theme.ts" },
    { wait: 800 }, { tool: "StructuredOutput", summary: "StructuredOutput" },
    { wait: 500 },
  ];
  if (bounce) {
    ops.push(
      { close: "returned", summary: "Pide cambios · devuelto al programador", cost: 0.015, turns: 4, detail: { review: { veredicto: "cambios",
        resumen: "Funciona, pero el tema se aplica después del primer render y produce un parpadeo.",
        hallazgos: [{ severidad: "media", detalle: "Aplicar el tema antes de montar la app (en main.ts o un script inline)." }, { severidad: "baja", detalle: "Falta aria-label en el interruptor." }] } } },
      { handoff: "Revisor → programador: parpadeo del tema al cargar", back: true },
      { open: "implement", title: "Corrección", reason: "[media] Aplicar el tema antes de montar la app.\n[baja] Falta aria-label en el interruptor.", from: "review" },
      { wait: 900 }, { tool: "Edit", summary: "Edit · src/main.ts", input: { file_path: "C:\\repo\\src\\main.ts" } },
      { wait: 800 }, { tool: "Edit", summary: "Edit · src/components/ThemeToggle.svelte", input: { file_path: "C:\\repo\\src\\components\\ThemeToggle.svelte" } },
      { wait: 600 },
      { close: "ok", summary: "4 archivo(s) con cambios", cost: 0.02, turns: 6, detail: { files: [...FILES, "src/main.ts"], result: "El tema se aplica en main.ts antes de montar; añadí aria-label." } },
      { handoff: "Programador → pruebas" },
      { open: "test", title: "Pruebas" },
      { wait: 1200 },
      { close: "ok", summary: "Pruebas aprobadas", detail: { command: "npm test", exitCode: 0, output: "Tests: 12 passed, 12 total" } },
      { handoff: "Programador → revisor" },
      { open: "review", title: "Revisión" },
      { wait: 1100 }, { tool: "Read", summary: "Read · src/main.ts" },
      { wait: 700 },
    );
  }
  ops.push(
    { close: "ok", summary: "Aprobado por el revisor", cost: 0.011, turns: 3, detail: { review: { veredicto: "aprobado", resumen: "Cumple los criterios; sin parpadeo y accesible.", hallazgos: [] } } },
    { finish: true },
  );
  return ops;
}

async function play(run: Run, ops: Op[], instant: boolean) {
  let cur: Step | null = null;
  const iter: Record<string, number> = {};
  for (const role of steps.filter((s) => s.runId === run.id).map((s) => s.role)) iter[role] = (iter[role] ?? 0) + 1;
  for (const op of ops) {
    if (run.status !== "ejecutando") return;
    if ("wait" in op) {
      if (instant) clock += op.wait * 4;
      else await new Promise((r) => setTimeout(r, op.wait));
      continue;
    }
    if ("open" in op) {
      iter[op.open] = (iter[op.open] ?? 0) + 1;
      const n = steps.filter((s) => s.runId === run.id).length + 1;
      cur = { id: id(), runId: run.id, seq: n, role: op.open, iteration: iter[op.open], status: "running", title: op.title, summary: "",
        detail: op.reason ? { reason: op.reason, from: op.from } : null, sessionId: "", costUsd: 0, turns: 0, startedAt: now(), finishedAt: "" } as Step;
      steps.push(cur);
      run.stage = op.open;
      emit(run, cur.id, "agent.started", "Agente iniciado · claude-sonnet", { model: "sonnet" });
    } else if ("tool" in op && cur) {
      const tid = "tu_" + id();
      if (op.tool === "Task") {
        // Subagente: corre en paralelo con sus propias acciones y termina más tarde.
        emit(run, cur.id, "agent.delegated", op.summary, { tool: "Task", toolUseId: tid, input: JSON.stringify(op.input ?? {}) });
        const step = cur;
        const inner = op.inner ?? [];
        const finish = () => emit(run, step.id, "tool.finished", "Subagente terminó", { toolUseId: tid, isError: false, result: op.returns ?? "" });
        if (instant) {
          inner.forEach((s) => emit(run, step.id, "tool.started", s, { tool: s.split(" ")[0], toolUseId: "tu_" + id(), parentToolUseId: tid }));
          finish();
        } else {
          inner.forEach((s, i) =>
            setTimeout(() => {
              const iid = "tu_" + id();
              emit(run, step.id, "tool.started", s, { tool: s.split(" ")[0], toolUseId: iid, parentToolUseId: tid });
              changed(run);
              setTimeout(() => { emit(run, step.id, "tool.finished", "Herramienta completada", { toolUseId: iid, isError: false, parentToolUseId: tid }); changed(run); }, 600);
            }, 700 + i * 900)
          );
          setTimeout(() => { finish(); changed(run); }, 900 + inner.length * 900);
        }
      } else {
        emit(run, cur.id, "tool.started", op.summary, { tool: op.tool, toolUseId: tid, input: JSON.stringify(op.input ?? {}) });
        if (instant) emit(run, cur.id, "tool.finished", "Herramienta completada", { toolUseId: tid, isError: false });
        else setTimeout(() => emit(run, cur!.id, "tool.finished", "Herramienta completada", { toolUseId: tid, isError: false }), 450);
      }
    } else if ("ev" in op && cur) {
      emit(run, cur.id, op.ev, op.summary, op.payload ?? {});
    } else if ("say" in op && cur) {
      emit(run, cur.id, "agent.message", op.say, { text: op.say });
    } else if ("close" in op && cur) {
      cur.status = op.close;
      cur.summary = op.summary;
      cur.detail = { ...(cur.detail ?? {}), ...(op.detail ?? {}) };
      cur.costUsd = op.cost ?? 0;
      cur.turns = op.turns ?? 0;
      cur.finishedAt = now();
      run.costUsd += cur.costUsd;
      if (cur.role === "test") emit(run, cur.id, "test.finished", op.summary, { ok: op.close === "ok" });
      else emit(run, cur.id, "agent.finished", `Agente terminó · ${cur.turns} turnos`, {});
    } else if ("handoff" in op) {
      emit(run, cur?.id ?? "", op.back ? "handoff.returned" : "handoff", op.handoff);
    } else if ("finish" in op) {
      const h = { id: id(), runId: run.id, seq: steps.filter((s) => s.runId === run.id).length + 1, role: "human", iteration: (iter.human ?? 0) + 1,
        status: "waiting", title: "Tu decisión", summary: "Esperando tu decisión", detail: null, sessionId: "", costUsd: 0, turns: 0, startedAt: now(), finishedAt: "" } as Step;
      steps.push(h);
      run.status = "revision";
      run.stage = "human";
      setTask(run.taskId, "revision");
      emit(run, h.id, "run.review", "Lista para tu revisión");
    }
    changed(run);
  }
}

// ---------- datos iniciales ----------
function mkProject(name: string, opts: Partial<Project>): Project {
  const p = { id: id(), name, repoPath: `C:\\proyectos\\${name}`, baseBranch: "main", testCommand: "npm test", usePlanner: true, useReviewer: true,
    maxFixes: 2, model: "", runCommand: "", skills: "catalogo", allowWeb: false, createdAt: now(), ...opts } as Project;
  projects.push(p);
  return p;
}
function mkTask(p: Project, title: string, goal: string, status = "pendiente"): Task {
  const t = { id: id(), projectId: p.id, title, goal, acceptance: "- Funciona en ambos temas\n- Las pruebas pasan", reference: "", status, createdAt: now(), updatedAt: now() } as Task;
  tasks.push(t);
  return t;
}
function mkRun(t: Task): Run {
  const attempt = runs.filter((r) => r.taskId === t.id).length + 1;
  const r = { id: id(), taskId: t.id, projectId: t.projectId, attempt, status: "ejecutando", stage: "plan", branch: "mc/" + id(), worktreePath: "",
    baseCommit: "", sessionId: "", feedback: "", costUsd: 0, turns: 0, error: "", diffStat: "", startedAt: now(), finishedAt: "" } as Run;
  runs.unshift(r);
  setTask(t.id, "ejecutando");
  emit(r, "", "run.started", `Intento ${attempt} · worktree ${r.branch} creado desde main`);
  return r;
}
function scenario(p: Project, bounce: boolean): Op[] {
  return [...firstPass(p.usePlanner), ...reviewLoop(p.useReviewer, bounce)];
}

const web = mkProject("tienda-web", {});
const api = mkProject("api-pagos", { usePlanner: false, testCommand: "go test ./..." });
mkProject("docs-internas", { useReviewer: false, testCommand: "" });

clock = -45 * 60_000;
const tDone = mkTask(web, "Paginación en el listado de pedidos", "Paginar /pedidos de 20 en 20 con navegación accesible.");
const rDone = mkRun(tDone);
play(rDone, scenario(web, false), true).then(() => {
  rDone.status = "aprobada";
  rDone.finishedAt = now();
  const h = steps.find((s) => s.runId === rDone.id && s.status === "waiting")!;
  h.status = "ok"; h.summary = "Aprobado y fusionado en main"; h.finishedAt = now();
  h.detail = { ...((h.detail as any) ?? {}), merge: demoMerge(rDone) };
  rDone.mergeCommit = "7d9b9a6c41e2";
  setTask(tDone.id, "completada");
});
clock = -20 * 60_000;
const tReview = mkTask(api, "Reintentos con backoff en webhooks", "Reintentar los webhooks fallidos con backoff exponencial (máx. 5).");
play(mkRun(tReview), scenario(api, false), true);
mkTask(web, "Exportar pedidos a CSV", "Botón en /pedidos que descarga el listado filtrado en CSV.");
const tFail = mkTask(api, "Migrar a Go 1.27", "Actualizar go.mod y arreglar avisos de vet.", "fallida");
clock = 0;
const tLive = mkTask(web, "Modo oscuro en Ajustes", "Añadir un interruptor de tema claro/oscuro en Ajustes que recuerde la preferencia.");
setTimeout(() => play(mkRun(tLive), scenario(web, true), false), 900);
void tFail;

const DIFF = `diff --git a/src/lib/theme.ts b/src/lib/theme.ts
new file mode 100644
--- /dev/null
+++ b/src/lib/theme.ts
@@ -0,0 +1,14 @@
+export type Theme = "light" | "dark";
+
+export function initialTheme(): Theme {
+  const saved = localStorage.getItem("theme") as Theme | null;
+  if (saved) return saved;
+  return matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
+}
+
+export function applyTheme(t: Theme) {
+  document.documentElement.dataset.theme = t;
+  localStorage.setItem("theme", t);
+}
diff --git a/src/routes/settings/+page.svelte b/src/routes/settings/+page.svelte
--- a/src/routes/settings/+page.svelte
+++ b/src/routes/settings/+page.svelte
@@ -1,6 +1,8 @@
 <script lang="ts">
   import Section from "$lib/Section.svelte";
+  import ThemeToggle from "$lib/../components/ThemeToggle.svelte";
 </script>

 <Section title="Apariencia">
-  <p>Próximamente.</p>
+  <ThemeToggle />
 </Section>
`;

// ---------- servicio ----------
const later = <T>(v: T) => new Promise<T>((r) => setTimeout(() => r(structuredClone(v)), 60));

export const service = {
  Status: () => later({ claudeFound: true, claudeVersion: "2.3.0 (Claude Code) · demo", activeRuns: 1, dataDir: "" }),
  PickFolder: () => later("C:\\proyectos\\nuevo-repo"),
  // La demo finge una carpeta sin git con una app de Vite dentro, para ver el aviso de preparación.
  InspectRepo: (path: string) =>
    later({
      root: path, branch: "", name: path.split("\\").pop() ?? "repo", isRepo: false, hasCommits: false,
      detected: { stack: "React · Vite", dir: "web", testCommand: "", runCommand: "cd web && npm run dev", installCommand: "npm install --prefix web", packageManager: "npm", static: false, empty: false },
    }),
  ListProjects: () =>
    later(
      projects.map((p) => {
        const counts: Record<string, number> = {};
        tasks.filter((t) => t.projectId === p.id).forEach((t) => (counts[t.status] = (counts[t.status] ?? 0) + 1));
        const runIds = new Set(runs.filter((r) => r.projectId === p.id).map((r) => r.id));
        const last = [...events].reverse().find((e) => runIds.has(e.runId) && e.type !== "tool.finished") ?? null;
        return { ...p, counts, lastEvent: last } as ProjectSummary;
      })
    ),
  GetProject: (pid: string) => later(projects.find((p) => p.id === pid)!),
  CreateProject: (name: string, path: string, baseBranch: string, testCommand: string, runCommand: string) =>
    later(mkProject(name || "nuevo-repo", { repoPath: path, baseBranch: baseBranch || "main", testCommand, runCommand })),
  UpdateProject: (p: Project) => {
    Object.assign(projects.find((x) => x.id === p.id)!, p);
    return later(undefined);
  },
  DeleteProject: (pid: string) => {
    projects.splice(projects.findIndex((p) => p.id === pid), 1);
    return later(undefined);
  },
  ListTasks: (pid: string) => later(tasks.filter((t) => t.projectId === pid).sort((a, b) => b.updatedAt.localeCompare(a.updatedAt))),
  CreateTask: (pid: string, title: string, goal: string, acceptance: string, reference: string) => {
    const t = mkTask(projects.find((p) => p.id === pid)!, title, goal);
    t.acceptance = acceptance;
    t.reference = reference;
    return later(t);
  },
  UpdateTask: (tid: string, title: string, goal: string, acceptance: string, reference: string) => {
    Object.assign(tasks.find((t) => t.id === tid)!, { title, goal, acceptance, reference });
    return later(undefined);
  },
  PickDocument: () => later("C:\\Users\\demo\\Documentos\\Requisitos cartelera.pdf"),
  DraftTasksFromDocument: (_pid: string, _path: string, _hint: string) =>
    new Promise((r) =>
      setTimeout(
        () =>
          r({
            tasks: [
              { title: "Cartelera con las películas de la semana", goal: "El documento pide una cartelera con título, póster y horarios de cada película. Hoy index.html solo tiene el encabezado.", acceptance: "- Se muestran al menos 3 películas\n- Cada una con título, póster y horarios\n- Se ve bien en móvil" },
              { title: "Pie de página con dirección y horarios del cine", goal: "Añadir un <footer> con la dirección y el horario de taquilla indicados en la sección 4 del documento.", acceptance: "- El pie aparece en todas las páginas\n- Incluye dirección y horario" },
              { title: "Página de detalle de película", goal: "Al pulsar una película se abre su ficha con sinopsis, duración y clasificación (sección 3).", acceptance: "- Cada película enlaza a su ficha\n- La ficha muestra sinopsis, duración y clasificación" },
            ],
            notes: "El repositorio ya tiene el encabezado y los estilos base, así que no hace falta una tarea para eso. El documento no indica de dónde salen los datos de las películas: se proponen datos de ejemplo en un JSON local.",
            costUsd: 0.011,
          }),
        2600
      )
    ),
  DeleteTask: (tid: string) => {
    tasks.splice(tasks.findIndex((t) => t.id === tid), 1);
    return later(undefined);
  },
  StartTask: (tid: string) => {
    const t = tasks.find((x) => x.id === tid)!;
    const p = projects.find((x) => x.id === t.projectId)!;
    const r = mkRun(t);
    changed(r);
    setTimeout(() => play(r, scenario(p, Math.random() > 0.4), false), 400);
    return later(r);
  },
  ListRuns: (tid: string) => later(runs.filter((r) => r.taskId === tid)),
  ListEvents: (rid: string) => later(events.filter((e) => e.runId === rid)),
  ListSteps: (rid: string) => later(steps.filter((s) => s.runId === rid)),
  CancelRun: (rid: string) => {
    const r = runs.find((x) => x.id === rid)!;
    r.status = "cancelada";
    steps.filter((s) => s.runId === rid && s.status === "running").forEach((s) => (s.status = "canceled"));
    setTask(r.taskId, "fallida");
    emit(r, "", "run.canceled", "Cancelado por ti");
    changed(r);
    return later(undefined);
  },
  ApproveRun: (rid: string) => {
    const r = runs.find((x) => x.id === rid)!;
    const h = steps.find((s) => s.runId === rid && s.status === "waiting");
    if (h) Object.assign(h, { status: "ok", summary: "Aprobado y fusionado en main", finishedAt: now(), detail: { ...((h.detail as any) ?? {}), merge: demoMerge(r) } });
    r.mergeCommit = (demoMerge(r) as any).commit;
    r.status = "aprobada";
    setTask(r.taskId, "completada");
    emit(r, h?.id ?? "", "run.approved", "Entrega aprobada y fusionada en main");
    changed(r);
    return later(undefined);
  },
  DiscardRun: (rid: string) => {
    const r = runs.find((x) => x.id === rid)!;
    const h = steps.find((s) => s.runId === rid && s.status === "waiting");
    if (h) Object.assign(h, { status: "canceled", summary: "Descartado", finishedAt: now() });
    r.status = "descartada";
    setTask(r.taskId, "pendiente");
    emit(r, "", "run.discarded", "Cambios descartados; la tarea vuelve a pendiente");
    changed(r);
    return later(undefined);
  },
  ReturnRun: (rid: string, feedback: string) => {
    const r = runs.find((x) => x.id === rid)!;
    const p = projects.find((x) => x.id === r.projectId)!;
    const h = steps.find((s) => s.runId === rid && s.status === "waiting");
    if (h) Object.assign(h, { status: "returned", summary: "Devuelto con comentarios", detail: { reason: feedback }, finishedAt: now() });
    r.status = "ejecutando";
    setTask(r.taskId, "ejecutando");
    emit(r, h?.id ?? "", "run.returned", "Devuelto por ti: " + feedback);
    changed(r);
    const ops: Op[] = [
      { handoff: "Tú → programador", back: true },
      { open: "implement", title: "Corrección", reason: feedback, from: "human" },
      { wait: 900 }, { tool: "Edit", summary: "Edit · src/components/ThemeToggle.svelte", input: { file_path: "C:\\repo\\src\\components\\ThemeToggle.svelte" } },
      { wait: 700 },
      { close: "ok", summary: "3 archivo(s) con cambios", cost: 0.01, turns: 3, detail: { files: FILES, result: "Apliqué tus comentarios." } },
      ...(p.testCommand ? ([{ handoff: "Programador → pruebas" }, { open: "test", title: "Pruebas" }, { wait: 1000 },
        { close: "ok", summary: "Pruebas aprobadas", detail: { command: p.testCommand, exitCode: 0, output: "ok" } }] as Op[]) : []),
      ...reviewLoop(p.useReviewer, false),
    ];
    setTimeout(() => play(r, ops, false), 300);
    return later(r);
  },
  GetDiff: () => later(DIFF),

  // ---------- levantar el proyecto (simulado: imita a Vite arrancando) ----------
  GetPreview: (key: string) => later(previews.get(key) ?? { key, dir: "", command: "", state: "stopped", url: "", lines: [], error: "", startedAt: "" }),
  StartPreview: (pid: string, rid: string) => {
    const key = rid || pid;
    const p = projects.find((x) => x.id === pid)!;
    const st: PreviewStatus = { key, dir: p.repoPath, command: "npm install --prefix cineapp && cd cineapp && npm run dev", state: "starting", url: "", lines: [], error: "", startedAt: now() };
    previews.set(key, st);
    const port = 5173 + previews.size - 1;
    const script = [
      "$ " + st.command,
      "added 142 packages, and audited 143 packages in 9s",
      "found 0 vulnerabilities",
      "> cineapp@0.0.0 dev",
      "> vite",
      `  VITE v5.4.10  ready in 412 ms`,
      `  ➜  Local:   http://localhost:${port}/`,
      "  ➜  Network: use --host to expose",
    ];
    script.forEach((text, i) =>
      setTimeout(() => {
        if (previews.get(key) !== st || st.state === "stopped") return;
        (st.lines ??= []).push(text);
        plL.forEach((f) => f({ key, text }));
        if (text.includes("Local:")) {
          st.state = "running";
          st.url = `http://localhost:${port}/`;
          psL.forEach((f) => f(structuredClone(st)));
        }
      }, 300 + i * (i < 2 ? 900 : 250))
    );
    return later(st);
  },
  StopPreview: (key: string) => {
    const st = previews.get(key);
    if (st) {
      st.state = "stopped";
      psL.forEach((f) => f(structuredClone(st)));
    }
    return later(undefined);
  },
  OpenURL: (url: string) => (window.open(url, "_blank"), later(undefined)),
  ListSkills: () => later({
    installed: [
      { id: "convenciones", name: "convenciones", description: "Reglas de estilo y nombres del equipo para este repositorio.", source: "proyecto", origin: "" },
      { id: "pdf", name: "pdf", description: "Leer, combinar y crear archivos PDF.", source: "personal", origin: "" },
    ],
    catalog: [
      { id: "frontend-design:frontend-design", name: "frontend-design", description: "Create distinctive, production-grade frontend interfaces with high design quality.", source: "catalogo", origin: "frontend-design · claude-plugins-official" },
      { id: "playground:playground", name: "playground", description: "Creates interactive HTML playgrounds to explore a design visually.", source: "catalogo", origin: "playground · claude-plugins-official" },
      { id: "security-guidance:security-review", name: "security-review", description: "Security review guidance for code changes.", source: "catalogo", origin: "security-guidance · claude-plugins-official" },
    ],
  }),
  DetectCommands: () => later({ stack: "React · Vite", dir: "cineapp", testCommand: "", runCommand: "cd cineapp && npm run dev", installCommand: "", packageManager: "npm", static: false, empty: false }),
  PickParentFolder: () => later("C:\\proyectos"),
  DefaultProjectsDir: () => later("C:\\proyectos"),
  CreateNewProject: (parent: string, name: string, description: string, start: boolean) => {
    const p = mkProject(name, { repoPath: `${parent}\\${name}`, baseBranch: "main", testCommand: "" });
    let taskId = "";
    if (description.trim()) {
      const t = mkTask(p, "Construir la primera versión", description);
      taskId = t.id;
      if (start) service.StartTask(t.id);
    }
    return later({ project: p, taskId });
  },
};

// Resultado simulado de una fusión (lo que el backend guarda al aprobar).
function demoMerge(r: Run) {
  const p = projects.find((x) => x.id === r.projectId)!;
  return {
    repo: p.repoPath,
    branch: p.baseBranch,
    commit: "7d9b9a6c41e2",
    work: "3f2a1b0c9d8e",
    added: 148,
    deleted: 9,
    files: [
      { path: "src/lib/theme.ts", status: "A", added: 52, deleted: 0, binary: false },
      { path: "src/components/ThemeToggle.svelte", status: "A", added: 71, deleted: 0, binary: false },
      { path: "src/routes/settings/+page.svelte", status: "M", added: 18, deleted: 6, binary: false },
      { path: "src/main.ts", status: "M", added: 7, deleted: 3, binary: false },
    ],
  };
}
