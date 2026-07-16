package api

import (
	"net/http"

	"gitdateeditor/internal/repo"
)

type statusRequest struct {
	Path string `json:"path"`
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	var req statusRequest
	if !decodeBody(w, r, &req) {
		return
	}
	writeJSON(w, repo.Open(req.Path).Status())
}

type commitsRequest struct {
	Path   string `json:"path"`
	Branch string `json:"branch"`
	Limit  int    `json:"limit"`
}

func handleCommits(w http.ResponseWriter, r *http.Request) {
	var req commitsRequest
	if !decodeBody(w, r, &req) {
		return
	}
	commits, err := repo.Open(req.Path).Log(req.Branch, req.Limit)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, commits)
}

// editsRequest is shared by the preview and apply endpoints - both take the
// same (path, branch, edits) shape and differ only in what they do with it.
type editsRequest struct {
	Path   string          `json:"path"`
	Branch string          `json:"branch"`
	Edits  []repo.DateEdit `json:"edits"`
}

func handlePreview(w http.ResponseWriter, r *http.Request) {
	var req editsRequest
	if !decodeBody(w, r, &req) {
		return
	}
	result, err := repo.Open(req.Path).Preview(req.Branch, req.Edits)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, result)
}

func handleApply(w http.ResponseWriter, r *http.Request) {
	var req editsRequest
	if !decodeBody(w, r, &req) {
		return
	}
	result, err := repo.Open(req.Path).Rewrite(req.Branch, req.Edits)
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
	if !decodeBody(w, r, &req) {
		return
	}
	stats, err := repo.Open(req.Path).LineStats(req.Hashes)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, stats)
}
