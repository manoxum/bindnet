package system

import (
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

// Quiet evita que uma consola pisque no ecrã.
func Quiet(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
