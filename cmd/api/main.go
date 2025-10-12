package main

import (
	"github.com/donyradjah/kasir-backend/internal/config"
	"github.com/donyradjah/kasir-backend/internal/database"
)

func main() {

	// Initialize configuration
	config.LoadConfig()

	// Initialize database connection
	database.Connect()

	// Here you can initialize your server, routes, etc.

}
