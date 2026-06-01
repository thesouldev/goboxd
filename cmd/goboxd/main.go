package main

import (
	"errors"
	"log"
	"net/http"
	"os"

	"goboxd/internal/api"
	"goboxd/internal/config"
)

func main() {
	cfg := config.Default()
	logger := log.New(os.Stdout, "", log.LstdFlags)
	server := api.NewServer(cfg, logger)

	logger.Printf("goboxd listening on %s", server.Addr())

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatalf("server failed: %v", err)
	}
}
