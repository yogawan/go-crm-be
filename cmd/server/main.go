// ./cmd/server/main.go
package main

import (
	"log"
	"net/http"

	"go-crm-be/internal/config"
	"go-crm-be/internal/database"
	"go-crm-be/internal/routes"
)

func main() {
	// Load environment configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Configuration error: ", err)
	}

	// Connect to Neon PostgreSQL
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Database connection error: ", err)
	}
	defer database.Close(db)

	log.Println("Connected to Neon PostgreSQL!")

	// Run database migrations
	if err := database.Migrate(db); err != nil {
		log.Fatal("Database migration error: ", err)
	}

	log.Println("Database migration completed!")

	// Setup HTTP routes
	router := routes.Setup(db)

	// Start HTTP server
	const port = ":8080"

	log.Println("CRM Backend running at http://localhost" + port)

	if err := http.ListenAndServe(port, router); err != nil {
		log.Fatal("Server error: ", err)
	}
}
