//go:build windows

package desktop

import (
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

// hideWindow prevents Windows from flashing a console box when we shell out
// to helper processes (powershell.exe for the folder picker, etc). Without
// this, every such call briefly pops up a black terminal window because the
// child process gets its own console even though our app has none.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}
