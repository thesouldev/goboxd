package handlers

import "net/http"

// HealthHandler returns 200 OK for liveness and readiness probes.
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
