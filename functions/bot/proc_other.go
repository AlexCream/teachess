//go:build !windows

package bot

import "os/exec"

func hideWindow(cmd *exec.Cmd) {}
