// GitDateEditor is a small cross-platform desktop app for visually editing
// git commit author/committer dates. It runs a local HTTP server (bound to
// 127.0.0.1 only) and displays its UI in a real native window via webview
// (WebView2 on Windows, WebKitGTK on Linux, WKWebView on macOS) - no browser
// tab, no address bar, no flashing console windows.
package main

import (
	"fmt"
	"os"
	"runtime"

	webview "github.com/webview/webview_go"
)

func init() {
	// webview's native event loop must run on the same OS thread that
	// created it (this matters most on macOS, where Cocoa requires the
	// main thread). Locking it here guarantees the Go scheduler never
	// moves our main goroutine to a different thread underneath it.
	runtime.LockOSThread()
}

func main() {
	url, err := startServer()
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to start local server:", err)
		os.Exit(1)
	}

	runNativeWindow(url)
}

// runNativeWindow opens the app's UI in a real OS window. If the native
// webview runtime isn't available on this machine (e.g. the WebView2
// runtime is missing on an older Windows install, or WebKitGTK isn't
// installed on Linux), it falls back to opening an app-style browser window
// instead of crashing outright.
func runNativeWindow(url string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintln(os.Stderr, "native window unavailable, falling back to browser:", r)
			openInBrowser(url)
			fmt.Println("GitDateEditor running at", url)
			fmt.Println("(Keep this process running while you use the app.)")
			select {} // block forever; the HTTP server runs in its own goroutine
		}
	}()

	w := webview.New(false)
	defer w.Destroy()
	w.SetTitle("GitDateEditor")
	w.SetSize(1280, 860, webview.HintNone)
	w.Navigate(url)
	w.Run() // blocks until the window is closed
}
