package hidden

import (
	"context"
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

// Cmd creates an exec.Cmd that does not open a console window on Windows.
func Cmd(ctx context.Context, name string, args ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, name, args...)
	Hide(c)
	return c
}

// Hide suppresses the console window for a command.
func Hide(c *exec.Cmd) {
	if c == nil {
		return
	}
	if c.SysProcAttr == nil {
		c.SysProcAttr = &syscall.SysProcAttr{}
	}
	c.SysProcAttr.HideWindow = true
	c.SysProcAttr.CreationFlags |= createNoWindow
}
