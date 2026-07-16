package api

import (
	"encoding/json"
	"net/http"

	"gitdateeditor/internal/desktop"
)

type browseRequest struct {
	Title string `json:"title"`
}

func handleBrowse(w http.ResponseWriter, r *http.Request) {
	var req browseRequest
	// Unlike the other endpoints, an empty or missing body is fine here -
	// it just means "use the default dialog title" - so decode errors are
	// intentionally ignored rather than routed through decodeBody.
	_ = json.NewDecoder(r.Body).Decode(&req)

	title := req.Title
	if title == "" {
		title = "Select Git Repository Folder"
	}
	path, err := desktop.BrowseForFolder(title)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, map[string]string{"path": path})
}
