package routes

import (
	"database/sql"

	"github.com/donyradjah/kasir-backend/internal/handlers"
	"github.com/donyradjah/kasir-backend/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

var (
	authHandler *handlers.AuthHandler

	penggunaHandler *handlers.PenggunaHandler
)

func SetupRoutes(app *fiber.App, db *sql.DB) {

	// Initialize handlers
	authHandler = handlers.NewAuthHandler(db)

	penggunaHandler = handlers.NewPenggunaHandler(db)

	// API version group
	api := app.Group("/api/v1")

	// ============================================================
	// PUBLIC ROUTES
	// ============================================================

	// Health check
	api.Get("/health", healthCheck)

	// Auth routes (public)
	authRoutes(api)
	// ============================================================
	// PROTECTED ROUTES
	// ============================================================
	protectedAuthRoutes(api)
	adminRoutes(api)

}

// healthCheck - Endpoint untuk health check
func healthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "ok",
		"message": "Server is running",
		"version": "1.0.0",
	})
}

// authRoutes - Public auth routes
func authRoutes(api fiber.Router) {
	auth := api.Group("/auth")

	auth.Post("/login", authHandler.Login)
}

// protectedAuthRoutes - Protected auth routes (butuh login)
func protectedAuthRoutes(api fiber.Router) {
	auth := api.Group("/auth")
	auth.Use(middleware.JWTMiddleware())
}

func adminRoutes(api fiber.Router) {
	admin := api.Group("/admin")
	admin.Use(middleware.JWTMiddleware())

	// Pengguna routes
	admin.Post("/pengguna", penggunaHandler.GetAll)
	admin.Post("/pengguna/detail", penggunaHandler.GetByID)
	admin.Post("/pengguna/create", penggunaHandler.Create)
	admin.Put("/pengguna/update", penggunaHandler.Update)
	admin.Put("/pengguna/update-password", penggunaHandler.ChangePassword)
	admin.Delete("/pengguna/delete", penggunaHandler.Delete)
	admin.Post("/pengguna/reset-password", penggunaHandler.ResetPassword)

}
