package main

import (
	"fmt"
	"log"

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

	fmt.Println("Loaded:", lang.Name)
}

