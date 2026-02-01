package main

import (
	"log"

	"github.com/shinvauh/fusion-observatory/backend/pkg/api"
	"github.com/shinvauh/fusion-observatory/backend/pkg/matching"
)

func main() {
	log.Println("Starting Fusion Observatory Engine...")

	// Initialize Core Engine
	orderBook := matching.NewOrderBook()

	// Initialize API Server
	server := api.NewServer(orderBook)

	// Run Server
	log.Println("Server listening on :8080")
	if err := server.Run(":8080"); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
