// Package desktop turns a local URL into a native desktop experience: an
// actual OS window (via webview) with a folder-picker dialog and, if the
// native webview runtime isn't available on this machine, a graceful
// fallback to an app-style browser window.
package desktop

import (
	"fmt"
	"os"

	webview "github.com/webview/webview_go"
)

// RunNativeWindow opens the app's UI in a real OS window and blocks until
// it's closed. If the native webview runtime isn't available (e.g. the
// WebView2 runtime is missing on an older Windows install, or WebKitGTK
// isn't installed on Linux), it falls back to an app-style browser window
// instead of crashing outright.
func RunNativeWindow(title, url string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintln(os.Stderr, "native window unavailable, falling back to browser:", r)
			OpenInBrowser(url)
			fmt.Println(title, "running at", url)
			fmt.Println("(Keep this process running while you use the app.)")
			select {} // block forever; the HTTP server runs in its own goroutine
		}
	}()

	w := webview.New(false)
	defer w.Destroy()
	w.SetTitle(title)
	w.SetSize(1280, 860, webview.HintNone)
	w.Navigate(url)
	w.Run() // blocks until the window is closed
}
