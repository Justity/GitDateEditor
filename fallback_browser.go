package main

import (
	"os/exec"
	"runtime"
)

// openInBrowser is used only as a fallback when the native window (webview)
// could not be created - for example if the WebView2 runtime is missing on
// Windows, or WebKitGTK isn't installed on Linux. It tries to open an
// "app style" window (no address bar / tabs) using whichever Chromium-based
// browser is available, falling back to the OS default browser handler.
func openInBrowser(url string) {
	launch := func(name string, args ...string) bool {
		cmd := exec.Command(name, args...)
		hideWindow(cmd)
		return cmd.Start() == nil
	}

	if runtime.GOOS == "windows" {
		for _, exe := range []string{"chrome", "msedge"} {
			if p, err := exec.LookPath(exe); err == nil {
				if launch(p, "--app="+url) {
					return
				}
			}
		}
		launch("rundll32", "url.dll,FileProtocolHandler", url)
		return
	}
	if runtime.GOOS == "darwin" {
		for _, name := range []string{"Google Chrome", "Microsoft Edge"} {
			if launch("open", "-na", name, "--args", "--app="+url) {
				return
			}
		}
		launch("open", url)
		return
	}
	for _, exe := range []string{"google-chrome", "chromium", "chromium-browser", "microsoft-edge"} {
		if p, err := exec.LookPath(exe); err == nil {
			if launch(p, "--app="+url) {
				return
			}
		}
	}
	launch("xdg-open", url)
}
