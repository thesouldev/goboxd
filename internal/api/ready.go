package api

import (
	"encoding/json"
	"net/http"
	"os/exec"

	"github.com/BriefJarl/goboxd-sandbox/internal/config"
)

type ReadyResponse struct {
	Status    string            `json:"status"`
	Checks    map[string]string `json:"checks"`
}

func ReadyHandler(w http.ResponseWriter, r *http.Request) {

	checks := map[string]string{}

	// Python check
	if _, err := exec.LookPath("python3"); err != nil {
		checks["python3"] = "missing"
	} else {
		checks["python3"] = "ok"
	}

	// G++ check
	if _, err := exec.LookPath("g++"); err != nil {
		checks["g++"] = "missing"
	} else {
		checks["g++"] = "ok"
	}

	// Registry check
	_, err := config.LoadRegistry("configs/languages.yaml")
	if err != nil {
		checks["registry"] = "failed"
	} else {
		checks["registry"] = "ok"
	}

	status := "ok"

	for _, v := range checks {
		if v != "ok" {
			status = "degraded"
			break
		}
	}

	resp := ReadyResponse{
		Status: status,
		Checks: checks,
	}

	if status != "ok" {
		w.WriteHeader(http.StatusServiceUnavailable)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
