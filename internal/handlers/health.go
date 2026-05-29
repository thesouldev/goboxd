package handlers

import "net/http"

// HealthHandler is a liveness probe — returns 200 if the process is alive.
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
