package runner

import (
	"path/filepath"
	"strings"

	"missioncontrol/internal/store"
)

func taskBlock(t store.Task) string {
	var b strings.Builder
	b.WriteString("## Tarea\n" + t.Title + "\n")
	if s := strings.TrimSpace(t.Goal); s != "" {
		b.WriteString("\n## Objetivo\n" + s + "\n")
	}
	if s := strings.TrimSpace(t.Acceptance); s != "" {
		b.WriteString("\n## Criterios de aceptación\n" + s + "\n")
	}
	if s := strings.TrimSpace(t.Reference); s != "" {
		b.WriteString("\n## Documento de referencia\n" + s + "\n" +
			"Es la fuente de verdad de los requisitos. Léelo (herramienta Read) cuando necesites detalle " +
			"y comprueba que el trabajo sea coherente con él. No lo modifiques.\n")
	}
	return b.String()
}

// refDirs devuelve la carpeta del documento de referencia para que el agente pueda leerlo.
func refDirs(t store.Task) []string {
	if strings.TrimSpace(t.Reference) == "" {
		return nil
	}
	return []string{filepath.Dir(t.Reference)}
}

func draftPrompt(doc, hint string) string {
	var b strings.Builder
	b.WriteString("Eres el analista de un equipo de desarrollo. Lee el documento " + doc + " con la herramienta Read " +
		"y explora este repositorio en solo lectura (no modifiques nada) para entender su estado actual.\n\n")
	b.WriteString("Convierte el documento en tareas concretas para el equipo:\n")
	b.WriteString("- Cada tarea debe poder resolverse en un solo cambio revisable (si el documento pide mucho, divídelo; máximo 8 tareas).\n")
	b.WriteString("- Omite lo que el repositorio ya cumple y menciónalo en 'observaciones'.\n")
	b.WriteString("- 'objetivo' explica qué lograr y el contexto necesario del documento, para que alguien que no lo leyó pueda trabajar.\n")
	b.WriteString("- 'criterios' es una lista en Markdown ('- ...') de condiciones verificables.\n")
	b.WriteString("- Escribe en español, salvo nombres propios, código o rutas.\n")
	if s := strings.TrimSpace(hint); s != "" {
		b.WriteString("\nIndicaciones de la persona:\n" + s + "\n")
	}
	return b.String()
}

func planPrompt(t store.Task) string {
	return "Eres el planificador de un equipo de desarrollo. Explora el repositorio en modo solo lectura " +
		"(no modifiques archivos) y prepara un plan breve y concreto para que el programador resuelva la tarea. " +
		"Sé económico: lee solo lo necesario. Si la tarea toca áreas independientes de un repositorio grande, " +
		"puedes lanzar subagentes (herramienta Task, tipo Explore) en paralelo, uno por área, con una descripción corta; " +
		"en repositorios pequeños explóralo tú directamente.\n\n" + taskBlock(t)
}

func implementPrompt(t store.Task, p *Plan) string {
	var b strings.Builder
	b.WriteString("Eres el programador de un equipo de desarrollo y trabajas en un git worktree aislado de este repositorio.\n")
	b.WriteString("Reglas: trabaja solo dentro de esta carpeta; no hagas commits ni cambies de rama. ")
	b.WriteString("Después de ti, otro proceso ejecutará las pruebas del proyecto y un revisor leerá tu diff. ")
	b.WriteString("Al final, resume en pocas líneas qué cambiaste.\n\n")
	b.WriteString(taskBlock(t))
	if p != nil {
		b.WriteString("\n## Plan del planificador\n" + p.Resumen + "\n")
		for _, s := range p.Pasos {
			b.WriteString("- " + s + "\n")
		}
		if len(p.Riesgos) > 0 {
			b.WriteString("\nRiesgos a vigilar:\n")
			for _, s := range p.Riesgos {
				b.WriteString("- " + s + "\n")
			}
		}
	}
	return b.String()
}

func fixPrompt(from, reason string) string {
	who := map[string]string{
		store.RoleTest:   "las pruebas del proyecto",
		store.RoleReview: "el revisor de código",
		store.RoleHuman:  "la persona responsable del proyecto",
	}[from]
	if who == "" {
		who = "el equipo"
	}
	return "Tu entrega fue devuelta por " + who + ". Corrige lo siguiente en el mismo worktree, " +
		"sin hacer commits, y vuelve a resumir los cambios:\n\n" + reason
}

func reviewPrompt(t store.Task, feedback, diff string) string {
	const max = 60000
	extra := ""
	if s := strings.TrimSpace(feedback); s != "" {
		extra = "\n## Indicaciones posteriores de la persona responsable\n" +
			"Forman parte de la tarea y tienen prioridad sobre el texto original:\n" + s + "\n"
	}
	if len(diff) > max {
		diff = diff[:max] + "\n… (diff recortado)"
	}
	if strings.TrimSpace(diff) == "" {
		diff = "(el programador no modificó archivos)"
	}
	return "Eres el revisor de código de un equipo de desarrollo. Revisa el cambio frente a la tarea y sus criterios. " +
		"Puedes leer archivos del repositorio para entender el contexto, pero no los modifiques.\n" +
		"Responde \"aprobado\" si cumple los criterios y no tiene errores importantes; \"cambios\" solo si hay " +
		"algo concreto que corregir (errores, criterios no cumplidos, riesgos reales). No pidas cambios por estilo menor.\n\n" +
		taskBlock(t) + extra + "\n## Diff\n```diff\n" + diff + "\n```\n"
}
