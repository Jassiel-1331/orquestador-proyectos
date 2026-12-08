// Package projectx reconoce el tipo de proyecto de una carpeta (Node, Go, Python…)
// para proponer cómo probarlo y cómo levantarlo, sin preguntar nada a la persona.
package projectx

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Detection es lo que Mission Control deduce de una carpeta.
type Detection struct {
	Stack          string `json:"stack"`          // descripción corta: "Node · Vite", "Go", "Sitio estático"…
	Dir            string `json:"dir"`            // subcarpeta donde vive la app ("" = la raíz)
	TestCommand    string `json:"testCommand"`    // sugerencia para el carril de pruebas
	RunCommand     string `json:"runCommand"`     // sugerencia para levantar el proyecto
	InstallCommand string `json:"installCommand"` // dependencias que faltan por instalar ("" = nada)
	PackageManager string `json:"packageManager"` // npm, pnpm, yarn o bun (solo Node)
	Static         bool   `json:"static"`         // HTML sin servidor: Mission Control lo sirve
	Empty          bool   `json:"empty"`          // la carpeta no tiene archivos (aparte de .git)
}

// skip son carpetas que nunca contienen la app principal.
var skip = map[string]bool{
	".git": true, "node_modules": true, "dist": true, "build": true, "vendor": true,
	".venv": true, "venv": true, "__pycache__": true, "bin": true, "obj": true, "target": true,
	".next": true, ".idea": true, ".vscode": true, ".claude": true,
}

// Detect analiza root y, si ahí no hay nada reconocible, sus subcarpetas directas.
func Detect(root string) Detection {
	if d, ok := detectDir(root); ok {
		return d
	}
	entries, _ := os.ReadDir(root)
	empty := true
	var subs []string
	for _, e := range entries {
		if e.Name() == ".git" {
			continue
		}
		empty = false
		if e.IsDir() && !skip[e.Name()] && !strings.HasPrefix(e.Name(), ".") {
			subs = append(subs, e.Name())
		}
	}
	if empty {
		return Detection{Empty: true}
	}
	sort.Strings(subs)
	for _, s := range subs {
		if d, ok := detectDir(filepath.Join(root, s)); ok {
			d.Dir = s
			prefix := "cd " + quote(s) + " && "
			if d.RunCommand != "" {
				d.RunCommand = prefix + d.RunCommand
			}
			if d.TestCommand != "" {
				d.TestCommand = prefix + d.TestCommand
			}
			if d.InstallCommand != "" {
				// Sin "cd": la instalación va encadenada antes de RunCommand, que ya entra en s.
				d.InstallCommand = installIn(d.PackageManager, quote(s))
			}
			return d
		}
	}
	return Detection{}
}

// installIn instala las dependencias de la subcarpeta dir sin cambiar de directorio.
func installIn(pm, dir string) string {
	switch pm {
	case "pnpm":
		return "pnpm install --dir " + dir
	case "yarn":
		return "yarn --cwd " + dir + " install"
	case "bun":
		return "bun install --cwd " + dir
	}
	return "npm install --prefix " + dir
}

func quote(s string) string {
	if strings.ContainsAny(s, " &()") {
		return `"` + s + `"`
	}
	return s
}

func exists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

func detectDir(dir string) (Detection, bool) {
	switch {
	case exists(dir, "package.json"):
		return detectNode(dir), true
	case exists(dir, "go.mod"):
		d := Detection{Stack: "Go", TestCommand: "go test ./..."}
		if exists(dir, "main.go") {
			d.RunCommand = "go run ."
		}
		return d, true
	case exists(dir, "Cargo.toml"):
		return Detection{Stack: "Rust", TestCommand: "cargo test", RunCommand: "cargo run"}, true
	case exists(dir, "manage.py"):
		return Detection{Stack: "Python · Django", TestCommand: "python manage.py test", RunCommand: "python manage.py runserver"}, true
	case exists(dir, "pyproject.toml") || exists(dir, "requirements.txt"):
		d := Detection{Stack: "Python"}
		if exists(dir, "tests") || exists(dir, "test") {
			d.TestCommand = "pytest"
		}
		for _, f := range []string{"app.py", "main.py"} {
			if exists(dir, f) {
				d.RunCommand = "python " + f
				break
			}
		}
		return d, true
	case hasExt(dir, ".csproj") || hasExt(dir, ".sln"):
		return Detection{Stack: ".NET", TestCommand: "dotnet test", RunCommand: "dotnet run"}, true
	case exists(dir, "index.html"):
		return Detection{Stack: "Sitio estático", Static: true}, true
	}
	return Detection{}, false
}

func hasExt(dir, ext string) bool {
	m, _ := filepath.Glob(filepath.Join(dir, "*"+ext))
	return len(m) > 0
}

func detectNode(dir string) Detection {
	var pkg struct {
		Scripts         map[string]string `json:"scripts"`
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if b, err := os.ReadFile(filepath.Join(dir, "package.json")); err == nil {
		json.Unmarshal(b, &pkg)
	}
	pm := "npm"
	switch {
	case exists(dir, "pnpm-lock.yaml"):
		pm = "pnpm"
	case exists(dir, "yarn.lock"):
		pm = "yarn"
	case exists(dir, "bun.lockb") || exists(dir, "bun.lock"):
		pm = "bun"
	}
	script := func(name string) string {
		if pm == "npm" && name != "test" && name != "start" {
			return "npm run " + name
		}
		return pm + " " + name
	}

	d := Detection{Stack: "Node", PackageManager: pm}
	has := func(dep string) bool {
		_, a := pkg.Dependencies[dep]
		_, b := pkg.DevDependencies[dep]
		return a || b
	}
	for _, fw := range []struct{ dep, name string }{
		{"next", "Next.js"}, {"vite", "Vite"}, {"react-scripts", "Create React App"},
		{"@angular/core", "Angular"}, {"astro", "Astro"}, {"@sveltejs/kit", "SvelteKit"},
		{"nuxt", "Nuxt"}, {"express", "Express"},
	} {
		if has(fw.dep) {
			d.Stack = "Node · " + fw.name
			break
		}
	}
	if has("react") && strings.HasSuffix(d.Stack, "Vite") {
		d.Stack = "React · Vite"
	}
	switch {
	case pkg.Scripts["dev"] != "":
		d.RunCommand = script("dev")
	case pkg.Scripts["start"] != "":
		d.RunCommand = script("start")
	case pkg.Scripts["serve"] != "":
		d.RunCommand = script("serve")
	}
	if t := pkg.Scripts["test"]; t != "" && !strings.Contains(t, "no test specified") {
		d.TestCommand = script("test")
	}
	if !exists(dir, "node_modules") {
		d.InstallCommand = pm + " install"
	}
	return d
}
