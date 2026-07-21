//go:build !windows

package gitcli

import "os/exec"

// hideWindow is a no-op on non-Windows platforms, where shelling out to git
// does not spawn a visible console window.
func hideWindow(cmd *exec.Cmd) {}
