package desktop

import (
	"os/exec"
	"runtime"
)

// OpenInBrowser is used only as a fallback when the native window (webview)
// could not be created. It tries to open an "app style" window (no address
// bar / tabs) using whichever Chromium-based browser is available, falling
// back to the OS default browser handler.
func OpenInBrowser(url string) {
	launch := func(name string, args ...string) bool {
		cmd := exec.Command(name, args...)
		hideWindow(cmd)
		return cmd.Start() == nil
	}

	switch runtime.GOOS {
	case "windows":
		for _, exe := range []string{"chrome", "msedge"} {
			if p, err := exec.LookPath(exe); err == nil {
				if launch(p, "--app="+url) {
					return
				}
			}
		}
		launch("rundll32", "url.dll,FileProtocolHandler", url)

	case "darwin":
		for _, name := range []string{"Google Chrome", "Microsoft Edge"} {
			if launch("open", "-na", name, "--args", "--app="+url) {
				return
			}
		}
		launch("open", url)

	default:
		for _, exe := range []string{"google-chrome", "chromium", "chromium-browser", "microsoft-edge"} {
			if p, err := exec.LookPath(exe); err == nil {
				if launch(p, "--app="+url) {
					return
				}
			}
		}
		launch("xdg-open", url)
	}
}
