//go:build windows

package gitcli

import (
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

// hideWindow prevents Windows from flashing a console box on every git
// invocation. Without it, editing a history with many commits would pop up a
// black terminal window for each git call during preview and final save.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}
