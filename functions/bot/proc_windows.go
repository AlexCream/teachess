//go:build windows

package bot

import (
	"os/exec"
	"syscall"
)

// hideWindow evita que se abra una ventana de consola para Stockfish.
func hideWindow(cmd *exec.Cmd) {
	const createNoWindow = 0x08000000
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
