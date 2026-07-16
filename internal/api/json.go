// Package api exposes GitDateEditor's local HTTP API and serves the
// embedded frontend. It is a thin transport layer: every handler decodes a
// request, delegates to internal/repo (or internal/desktop for the folder
// picker), and encodes the result - no git or business logic lives here.
package api

import (
	"encoding/json"
	"log"
	"net/http"
)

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

// decodeBody decodes a JSON request body into dst, writing a 400 response
// and returning false on failure so the caller can just `return`.
func decodeBody(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return false
	}
	return true
}
