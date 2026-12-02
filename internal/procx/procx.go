// Package procx lanza procesos externos sin abrir ventanas de consola y
// permite terminar un proceso junto con todos sus hijos.
package procx

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Command crea un comando con argumentos explícitos (sin pasar por un shell).
func Command(ctx context.Context, dir, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	configure(cmd)
	return cmd
}

// Output ejecuta el comando y devuelve stdout; si falla, el error incluye stderr.
func Output(ctx context.Context, dir, name string, args ...string) (string, error) {
	cmd := Command(ctx, dir, name, args...)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = strings.TrimSpace(out.String())
		}
		return out.String(), fmt.Errorf("%s %s: %v: %s", name, strings.Join(args, " "), err, msg)
	}
	return out.String(), nil
}

// KillTree termina el proceso y todos sus descendientes.
func KillTree(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	return killTree(cmd)
}
