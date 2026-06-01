package api

import (
	"encoding/json"
	"net/http"
	"runtime"

	"github.com/BriefJarl/goboxd-sandbox/internal/config"
)

func InfoHandler(w http.ResponseWriter, r *http.Request) {

	registry, _ := config.LoadRegistry(
		"configs/languages.yaml",
	)

	resp := map[string]interface{}{
		"service": "goboxd",
		"go_version": runtime.Version(),
		"languages": registry.Languages,
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(resp)
}
