package runner

import (
	"fmt"
	"strings"

	"missioncontrol/internal/store"
)

// Convención de commits en los repositorios que gestiona RepoHive:
//
//   - El trabajo del equipo es un commit cuyo AUTOR es gitx.AgentIdentity
//     («RepoHive · agente programador») y lleva trailers con rol, tarea e intento.
//   - La fusión en la rama base la firma la persona que aprobó (la identidad de git
//     configurada en su equipo) y lleva el trailer Approved-by.
//
// Así `git log --format='%an %s'` distingue a simple vista qué escribió el agente y
// qué decidió la persona, y `git log --format='%(trailers)'` permite rastrear cada
// commit hasta la tarea y el intento en RepoHive.

// mergeSubject es el asunto de la fusión; gitx.FindMerge lo usa para encontrarla después.
func mergeSubject(task store.Task) string { return "RepoHive: " + task.Title }

// legacyMergeSubject es el asunto que usaban las fusiones aprobadas cuando la app se
// llamaba Mission Control; se sigue buscando para no perder su diff.
func legacyMergeSubject(task store.Task) string { return "Mission Control: " + task.Title }

// teamRoles enumera los roles que intervienen según los ajustes del proyecto.
func teamRoles(p store.Project) string {
	roles := []string{}
	if p.UsePlanner {
		roles = append(roles, "planificador")
	}
	roles = append(roles, "programador")
	if strings.TrimSpace(p.TestCommand) != "" {
		roles = append(roles, "pruebas")
	}
	if p.UseReviewer {
		roles = append(roles, "revisor")
	}
	return strings.Join(roles, ", ")
}

// agentCommitMessage es el mensaje del commit con el trabajo del equipo de agentes.
func agentCommitMessage(task store.Task, run store.Run, p store.Project) string {
	var b strings.Builder
	fmt.Fprintf(&b, "feat: %s\n\n", task.Title)
	fmt.Fprintf(&b, "Trabajo del equipo de agentes de RepoHive (intento %d).\n", run.Attempt)
	if goal := firstLine(task.Goal); goal != "" {
		fmt.Fprintf(&b, "Objetivo: %s\n", goal)
	}
	b.WriteString("\n")
	fmt.Fprintf(&b, "Agent: RepoHive · programador\n")
	fmt.Fprintf(&b, "Agent-Roles: %s\n", teamRoles(p))
	fmt.Fprintf(&b, "Task: %s\n", task.ID)
	fmt.Fprintf(&b, "Run: %s\n", run.ID)
	fmt.Fprintf(&b, "Attempt: %d\n", run.Attempt)
	b.WriteString("Co-Authored-By: Claude <noreply@anthropic.com>\n")
	return b.String()
}

// mergeMessage es el mensaje de la fusión que firma la persona al aprobar.
func mergeMessage(task store.Task, run store.Run, approver string) string {
	var b strings.Builder
	b.WriteString(mergeSubject(task) + "\n\n")
	b.WriteString("Revisado y aprobado por una persona en RepoHive.\n\n")
	fmt.Fprintf(&b, "Task: %s\n", task.ID)
	fmt.Fprintf(&b, "Run: %s\n", run.ID)
	fmt.Fprintf(&b, "Attempt: %d\n", run.Attempt)
	if approver != "" {
		fmt.Fprintf(&b, "Approved-by: %s\n", approver)
	}
	return b.String()
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	if r := []rune(s); len(r) > 120 {
		s = string(r[:119]) + "…"
	}
	return s
}

// deniedNote explica a la persona qué acciones le faltaron al programador. En segundo
// plano nadie puede aprobarlas, así que repetir la corrección no las resolvería (RN-09).
func deniedNote(denied []string, web bool) string {
	n := "El programador necesitó acciones que la app no le permite en segundo plano: " + strings.Join(denied, " · ") + ". "
	if !web {
		n += "Si necesita consultar internet, activa «Permitir internet al programador» en los ajustes del proyecto y devuélvelo. "
	}
	return n + "Los comandos de terminal que piden aprobación (como curl o node) no se permiten: ejecútalos tú en la carpeta del intento o pídele otra forma de hacerlo."
}
