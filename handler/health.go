package handler

import "net/http"

func healthHandler(w http.ResponseWriter, r *http.Request) {
	// Phase 1: lightweight health endpoint for local checks and App Engine readiness probes.
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
