package main

import (
	"log"

	"bookmark-server/clients"
	"bookmark-server/controller"
	"bookmark-server/service"
	"github.com/joho/godotenv"
)

// @title Bookmark API
// @version 1.0
// @description This is a sample server for a bookmarking application.

// @host localhost:8080
// @BasePath /api/v1
func main() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Initialize repository
	repo, err := clients.NewMongoRepo()
	if err != nil {
		log.Fatalf("Failed to create repository: %v", err)
	}

	// Initialize scraping client
	scrapingClient := clients.NewScrapingClient()

	// Initialize service
	service := service.NewService(repo, scrapingClient)

	// Initialize API server
	server := controller.NewAPIServer(service)

	// Run server
	log.Println("Starting server on :8080")
	server.Run(":8080")
}
