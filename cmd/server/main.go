package main

import (
	"log"

	"voice-recorder-backend/internal/config"
	"voice-recorder-backend/internal/server"
)

func main() {
	cfg := config.Load()

	r := server.SetupRouter(cfg)

	log.Printf("Server running on %s\n", cfg.AppPort)

	if err := r.Run(cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
