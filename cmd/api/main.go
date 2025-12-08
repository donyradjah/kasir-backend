// cmd/api/main.go
package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/donyradjah/kasir-backend/internal/config"
	"github.com/donyradjah/kasir-backend/internal/database"
	"github.com/donyradjah/kasir-backend/internal/routes"
	password_helper "github.com/donyradjah/kasir-backend/pkg/helper/password-helper"
	route_helper "github.com/donyradjah/kasir-backend/pkg/helper/route-helper"
	"github.com/gofiber/fiber/v2"

	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

func main() {
	// ASCII Banner
	printBanner()

	// Step 1: Load configuration
	log.Println("📋 Loading configuration...")
	config.LoadConfig()
	cfg := config.GetConfig()

	// Step 2: Initialize database connection
	log.Println("🔌 Connecting to database...")
	database.Connect()
	defer database.Close()

	// Step 3: Initialize Fiber app
	log.Println("🚀 Initializing Fiber application...")
	app := fiber.New(fiber.Config{
		AppName:               "Kasir Backend API",
		ServerHeader:          "Fiber",
		StrictRouting:         false,
		CaseSensitive:         false,
		DisableStartupMessage: false,
	})

	// Step 4: Setup global middlewares
	setupMiddlewares(app, cfg)

	// Step 5: Setup routes
	log.Println("🛣️  Setting up routes...")
	routes.SetupRoutes(app, database.GetDB())

	// Print registered routes in development mode
	if cfg.IsDevelopment() {
		log.Println("📝 Registered Routes:")
		printRoutes(app)
	}

	// Step 6: Start server with graceful shutdown
	startServer(app, cfg)
}

// printRoutes - Print all registered routes
func printRoutes(app *fiber.App) {
	log.Println("╔════════════════════════════════════════════════════╗")
	log.Println("║              📋 REGISTERED ROUTES                   ║")
	log.Println("╚════════════════════════════════════════════════════╝")

	route_helper.PrintRoutes(app)

	log.Println("╔════════════════════════════════════════════════════╗")
	log.Println("║               🚀 Server is ready                    ║")
	log.Println("╚════════════════════════════════════════════════════╝")
}

// setupMiddlewares - Setup global middlewares
func setupMiddlewares(app *fiber.App, cfg *config.Config) {
	// Recover from panics
	app.Use(recover.New(recover.Config{
		EnableStackTrace: cfg.IsDevelopment(),
	}))

	// Request ID
	app.Use(requestid.New())

	// Logger middleware (only in development)
	if cfg.IsDevelopment() {
		app.Use(logger.New(logger.Config{
			Format:     "[${time}] ${status} - ${latency} ${method} ${path}\n",
			TimeFormat: "15:04:05",
			TimeZone:   "Local",
		}))
	}

	// CORS middleware
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowCredentials: false,
		ExposeHeaders:    "Content-Length, X-Request-ID",
		MaxAge:           3600,
	}))
}

// startServer - Start server with graceful shutdown
func startServer(app *fiber.App, cfg *config.Config) {
	// Channel to listen for interrupt signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	passDefault, err := password_helper.HashPassword("Password123!")
	if err != nil {
		log.Printf("❌ Failed to hash default password: %v", err)
	} else {
		log.Printf("🔐 Default admin password hash: %s", passDefault)
	}

	// Start server in goroutine
	go func() {
		log.Printf("✅ Server is running on http://localhost%s", cfg.ServerPort)
		log.Printf("📊 Environment: %s", cfg.AppEnv)
		log.Println("🎯 Press Ctrl+C to stop the server")
		log.Println("======================================================")

		if err := app.Listen(cfg.ServerPort); err != nil {
			log.Fatalf("❌ Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	<-quit
	log.Println("\n⚠️  Shutting down server...")

	// Gracefully shutdown server
	if err := app.Shutdown(); err != nil {
		log.Printf("❌ Server forced to shutdown: %v", err)
	}

	// Close database connection
	if err := database.Close(); err != nil {
		log.Printf("❌ Failed to close database: %v", err)
	}

	log.Println("✅ Server stopped gracefully")
}

// printBanner - Print ASCII banner
func printBanner() {
	banner := `
======================================================
   _  __          _        ____             _                  _ 
  | |/ /__ _ ___ (_)_ __  | __ )  __ _  ___| | _____ _ __   __| |
  | ' // _' / __|| | '__| |  _ \ / _' |/ __| |/ / _ \ '_ \ / _' |
  | . \ (_| \__ \| | |    | |_) | (_| | (__|   <  __/ | | | (_| |
  |_|\_\__,_|___/|_|_|    |____/ \__,_|\___|_|\_\___|_| |_|\__,_|
                                                                  
  Point of Sale System - Backend API
  Version: 1.0.0
======================================================
`
	fmt.Println(banner)
}
