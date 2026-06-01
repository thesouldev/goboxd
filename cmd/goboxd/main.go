package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/BriefJarl/goboxd-sandbox/internal/api"
)

func main() {
	r := chi.NewRouter()

	r.Use(api.RequestIDMiddleware)

	r.Get("/healthz", api.HealthHandler)
        r.Get("/readyz", api.ReadyHandler)
        r.Get("/info", api.InfoHandler)

	r.Post("/run", api.RunHandler)

	server := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	go func() {
		log.Println("server starting on :8080")

		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)

	signal.Notify(
		stop,
		os.Interrupt,
		syscall.SIGTERM,
	)

	<-stop

	log.Println("shutdown signal received")

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	err := server.Shutdown(ctx)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("server stopped gracefully")
}
