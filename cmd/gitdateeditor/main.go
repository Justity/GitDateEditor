// Command gitdateeditor is a small cross-platform desktop app for visually
// editing git commit author/committer dates. It runs a local HTTP server
// (bound to 127.0.0.1 only) and displays its UI in a real native window via
// webview (WebView2 on Windows, WebKitGTK on Linux, WKWebView on macOS) - no
// browser tab, no address bar, no flashing console windows.
package main

import (
	"fmt"
	"os"
	"runtime"

	"gitdateeditor/internal/api"
	"gitdateeditor/internal/desktop"
)

const appTitle = "GitDateEditor"

func init() {
	// webview's native event loop must run on the same OS thread that
	// created it (this matters most on macOS, where Cocoa requires the
	// main thread). Locking it here guarantees the Go scheduler never
	// moves our main goroutine to a different thread underneath it.
	runtime.LockOSThread()
}

func main() {
	url, err := api.Start()
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to start local server:", err)
		os.Exit(1)
	}

	desktop.RunNativeWindow(appTitle, url)
}
