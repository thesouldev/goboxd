package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/BriefJarl/goboxd-sandbox/internal/api"
	"github.com/BriefJarl/goboxd-sandbox/internal/config"
)

func main() {
	registry, err := config.LoadRegistry("configs/languages.yaml")
	if err != nil {
		log.Fatal(err)
	}

	lang, err := registry.Get("py3")
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Loaded:", lang.Name)

	r := chi.NewRouter()

	r.Get("/healthz", api.HealthHandler)
	r.Post("/run", api.RunHandler)

	log.Println("server starting on :8080")

	err = http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatal(err)
	}
}
