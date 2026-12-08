// Preferencias de la interfaz (tema y modo sencillo), guardadas en localStorage.

type Theme = "light" | "dark";

function read(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}
function write(key: string, v: string) {
  try {
    localStorage.setItem(key, v);
  } catch {
    /* sin almacenamiento: la preferencia dura la sesión */
  }
}

const systemDark = () => typeof matchMedia !== "undefined" && matchMedia("(prefers-color-scheme: dark)").matches;

class Prefs {
  theme = $state<Theme>((read("mc.theme") as Theme) ?? (systemDark() ? "dark" : "light"));
  friendly = $state(read("mc.friendly") === "1");
  /** Panel de detalles: fijado al lado del lienzo o flotante encima (se cierra solo). */
  inspectorPinned = $state(read("mc.inspector.pinned") !== "0");
  /** Panel de detalles abierto o plegado en la barra lateral. */
  inspectorOpen = $state(read("mc.inspector.open") !== "0");

  setInspector(open: boolean, pinned = this.inspectorPinned) {
    this.inspectorOpen = open;
    this.inspectorPinned = pinned;
    write("mc.inspector.open", open ? "1" : "0");
    write("mc.inspector.pinned", pinned ? "1" : "0");
  }

  constructor() {
    this.apply();
  }

  apply() {
    document.documentElement.dataset.theme = this.theme;
  }

  toggleTheme() {
    this.theme = this.theme === "dark" ? "light" : "dark";
    write("mc.theme", this.theme);
    this.apply();
  }

  toggleFriendly() {
    this.friendly = !this.friendly;
    write("mc.friendly", this.friendly ? "1" : "0");
  }
}

export const prefs = new Prefs();
