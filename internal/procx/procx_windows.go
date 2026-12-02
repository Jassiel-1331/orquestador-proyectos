//go:build windows

package procx

import (
	"context"
	"os/exec"
	"strconv"
	"syscall"
)

const createNoWindow = 0x08000000

func configure(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}

// Shell ejecuta un comando definido por el usuario (p. ej. `npm test`) con cmd.exe.
// La línea se pasa tal cual: el escapado de Go (\") rompería las comillas de cmd.
func Shell(ctx context.Context, dir, line string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "cmd.exe")
	cmd.Dir = dir
	configure(cmd)
	cmd.SysProcAttr.CmdLine = `cmd.exe /d /s /c "` + line + `"`
	return cmd
}

func killTree(cmd *exec.Cmd) error {
	k := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid))
	configure(k)
	if err := k.Run(); err != nil {
		return cmd.Process.Kill()
	}
	return nil
}
