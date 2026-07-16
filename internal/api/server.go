package api

import (
	"io/fs"
	"log"
	"net"
	"net/http"
	"strconv"
)

// Start wires up routes, binds to an available port on 127.0.0.1 (never
// exposed outside the machine), and begins serving in the background. It
// returns the URL the app's UI is reachable at.
func Start() (string, error) {
	frontend, err := fs.Sub(webFiles, "web")
	if err != nil {
		return "", err
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(frontend)))
	mux.HandleFunc("/api/status", handleStatus)
	mux.HandleFunc("/api/commits", handleCommits)
	mux.HandleFunc("/api/preview", handlePreview)
	mux.HandleFunc("/api/apply", handleApply)
	mux.HandleFunc("/api/linestats", handleLineStats)
	mux.HandleFunc("/api/browse", handleBrowse)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	addr := ln.Addr().(*net.TCPAddr)
	url := "http://127.0.0.1:" + strconv.Itoa(addr.Port)

	go func() {
		if err := http.Serve(ln, mux); err != nil {
			log.Println("server error:", err)
		}
	}()

	return url, nil
}
