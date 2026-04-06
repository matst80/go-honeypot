package main

import (
	"log"
	"time"

	"github.com/mats/honeypot/honeypot"
)

func main() {
	cfg, err := LoadConfig("config.json")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	logger, err := honeypot.NewLogger(cfg.LogFile)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Close()

	log.Printf("Starting honeypot...")
	log.Printf("Listening on ports: %v", cfg.Ports)

	timeout := time.Duration(cfg.ReadTimeoutSecs) * time.Second

	// Start a listener for each port defined in config
	for _, p := range cfg.Ports {
		go honeypot.StartListener(p, timeout, logger)
	}

	// Block forever
	select {}
}
