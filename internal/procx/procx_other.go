//go:build !windows

package procx

import (
	"context"
	"os/exec"
	"syscall"
)

func configure(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// Shell ejecuta un comando definido por el usuario (p. ej. `npm test`) con /bin/sh.
func Shell(ctx context.Context, dir, line string) *exec.Cmd {
	return Command(ctx, dir, "/bin/sh", "-c", line)
}

func killTree(cmd *exec.Cmd) error {
	return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}
