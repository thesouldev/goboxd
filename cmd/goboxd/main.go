package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/BriefJarl/goboxd-sandbox/internal/api"
	"github.com/BriefJarl/goboxd-sandbox/internal/config"
	"github.com/BriefJarl/goboxd-sandbox/internal/sandbox"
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

	ws, err := sandbox.NewWorkspace(
		"solution.cpp",
		`#include <iostream>
using namespace std;

int main() {
    cout << "hello cpp";
    return 0;
}`,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer ws.Cleanup()

	result := sandbox.ExecuteCPP(ws)

	log.Println("stdout:", result.Stdout)
	log.Println("stderr:", result.Stderr)
	log.Println("error:", result.Err)

	r := chi.NewRouter()

	r.Get("/healthz", api.HealthHandler)
	r.Post("/run", api.RunHandler)

	log.Println("server starting on :8080")

	err = http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatal(err)
	}
}
