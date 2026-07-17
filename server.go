package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net"
	"net/http"
	"strconv"
)

//go:embed web
var webFS embed.FS

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Println("json encode error:", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	writeJSON(w, map[string]string{"error": msg})
}

type statusRequest struct {
	Path string `json:"path"`
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	var req statusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	writeJSON(w, GetRepoStatus(req.Path))
}

type commitsRequest struct {
	Path   string `json:"path"`
	Branch string `json:"branch"`
	Limit  int    `json:"limit"`
}

func handleCommits(w http.ResponseWriter, r *http.Request) {
	var req commitsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	commits, err := ListCommits(req.Path, req.Branch, req.Limit)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, commits)
}

type editsRequest struct {
	Path   string     `json:"path"`
	Branch string     `json:"branch"`
	Edits  []DateEdit `json:"edits"`
}

func handlePreview(w http.ResponseWriter, r *http.Request) {
	var req editsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	result, err := BuildPreview(req.Path, req.Branch, req.Edits)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, result)
}

func handleApply(w http.ResponseWriter, r *http.Request) {
	var req editsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	result, err := RewriteDates(req.Path, req.Branch, req.Edits)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, result)
}

type lineStatsRequest struct {
	Path   string   `json:"path"`
	Hashes []string `json:"hashes"`
}

func handleLineStats(w http.ResponseWriter, r *http.Request) {
	var req lineStatsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	stats, err := GetLineStats(req.Path, req.Hashes)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, stats)
}

type browseRequest struct {
	Title string `json:"title"`
}

func handleBrowse(w http.ResponseWriter, r *http.Request) {
	var req browseRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	title := req.Title
	if title == "" {
		title = "Select Git Repository Folder"
	}
	path, err := BrowseForFolder(title)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, map[string]string{"path": path})
}

// startServer wires up routes and starts listening on an available local
// port, returning the URL it is reachable at.
func startServer() (string, error) {
	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		return "", err
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(sub)))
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
