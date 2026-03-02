package main

import (
	"log"
	"net/http"

	"org-structure-api/internal/app"
	"org-structure-api/internal/config"
)

func main() {
	cfg := config.FromEnv()

	h, err := app.Build(cfg)
	if err != nil {
		log.Fatalf("build app: %v", err)
	}

	log.Printf("listening on %s", cfg.HTTPAddr)
	if err := http.ListenAndServe(cfg.HTTPAddr, h); err != nil {
		log.Fatal(err)
	}
}
