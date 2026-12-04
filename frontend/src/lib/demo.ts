// Backend simulado para diseñar la interfaz sin Wails (solo en `vite dev` con ?demo).
// Reproduce el flujo real del equipo: planificar → programar → probar → revisar → tú,
// con devoluciones automáticas. No se incluye en la compilación de producción.
import type { Changed, MCEvent, Project, ProjectSummary, Run, Step, Task } from "./api";

type Listener<T> = (v: T) => void;
const evL = new Set<Listener<MCEvent>>();
const chL = new Set<Listener<Changed>>();

export const bus = {
  onEvent: (fn: Listener<MCEvent>) => (evL.add(fn), () => evL.delete(fn)),
  onChanged: (fn: Listener<Changed>) => (chL.add(fn), () => chL.delete(fn)),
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
  | { tool: string; summary: string; input?: any }
  | { say: string }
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
      { wait: 900 }, { tool: "Read", summary: "Read · src/routes/settings/+page.svelte" },
      { wait: 800 }, { tool: "Grep", summary: "Grep · prefers-color-scheme" },
      { wait: 900 }, { tool: "Read", summary: "Read · src/app.css" },
      { wait: 700 }, { tool: "StructuredOutput", summary: "StructuredOutput" },
      { wait: 600 },
      { close: "ok", summary: "Plan listo", cost: 0.012, turns: 6, detail: { plan: {
        resumen: "Añadir un interruptor de tema en Ajustes que persista la preferencia y respete el tema del sistema.",
        pasos: ["Crear src/lib/theme.ts con lectura/escritura en localStorage", "Componente ThemeToggle accesible (role=switch)", "Insertarlo en la página de ajustes", "Variables CSS para ambos temas"],
        archivos: FILES, riesgos: ["Parpadeo del tema al cargar si se aplica tarde"] } } },
      { handoff: "Planificador → programador" },
    );
  } else ops.push({ handoff: "Tarea → programador" });
  ops.push(
    { open: "implement", title: "Programación" },
    { wait: 800 }, { say: "Voy a crear el módulo de tema y luego el componente." },
    { wait: 900 }, { tool: "Read", summary: "Read · src/app.css" },
    { wait: 1000 }, { tool: "Write", summary: "Write · src/lib/theme.ts", input: { file_path: "C:\\repo\\src\\lib\\theme.ts" } },
    { wait: 1100 }, { tool: "Task", summary: "Task · Buscar usos de colores fijos en componentes" },
    { wait: 1400 }, { tool: "Write", summary: "Write · src/components/ThemeToggle.svelte", input: { file_path: "C:\\repo\\src\\components\\ThemeToggle.svelte" } },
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
      const type = op.tool === "Task" ? "agent.delegated" : "tool.started";
      emit(run, cur.id, type, op.summary, { tool: op.tool, input: JSON.stringify(op.input ?? {}) });
      emit(run, cur.id, "tool.finished", "Herramienta completada", { isError: false });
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
    maxFixes: 2, model: "", createdAt: now(), ...opts } as Project;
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
  h.status = "ok"; h.summary = "Aprobado y fusionado"; h.finishedAt = now();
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
  InspectRepo: (path: string) => later({ root: path, branch: "main", name: path.split("\\").pop() ?? "repo" }),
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
  CreateProject: (name: string, path: string, baseBranch: string, testCommand: string) =>
    later(mkProject(name || "nuevo-repo", { repoPath: path, baseBranch: baseBranch || "main", testCommand })),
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
    if (h) Object.assign(h, { status: "ok", summary: "Aprobado y fusionado", finishedAt: now() });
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
};
