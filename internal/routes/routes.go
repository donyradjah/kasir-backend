package routes

import (
	"database/sql"

	"github.com/donyradjah/kasir-backend/internal/handlers/auth-handler"
	"github.com/donyradjah/kasir-backend/internal/handlers/kategori-handler"
	pengguna_handler "github.com/donyradjah/kasir-backend/internal/handlers/pengguna-handler"
	satuan_handler "github.com/donyradjah/kasir-backend/internal/handlers/satuan-handler"
	"github.com/donyradjah/kasir-backend/internal/middleware"
	"github.com/gofiber/fiber/v2"
)

var (
	authHandler *auth_handler.AuthHandler

	kategoriHandler *kategori_handler.KategoriHandler
	penggunaHandler *pengguna_handler.PenggunaHandler
	satuanHandler   *satuan_handler.SatuanHandler
)

func SetupRoutes(app *fiber.App, db *sql.DB) {

	// Initialize handlers
	authHandler = auth_handler.NewAuthHandler(db)
	kategoriHandler = kategori_handler.NewKategoriHandler(db)
	penggunaHandler = pengguna_handler.NewPenggunaHandler(db)
	satuanHandler = satuan_handler.NewSatuanHandler(db)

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

	// Admin routes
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
	admin.Use(middleware.RoleMiddleware("admin"))

	// Kategori routes
	admin.Post("/kategori", kategoriHandler.GetAll)
	admin.Post("/kategori/detail", kategoriHandler.GetByID)
	admin.Post("/kategori/create", kategoriHandler.Create)
	admin.Put("/kategori/update", kategoriHandler.Update)
	admin.Delete("/kategori/delete", kategoriHandler.Delete)

	// Pengguna routes
	admin.Post("/pengguna", penggunaHandler.GetAll)
	admin.Post("/pengguna/detail", penggunaHandler.GetByID)
	admin.Post("/pengguna/create", penggunaHandler.Create)
	admin.Put("/pengguna/update", penggunaHandler.Update)
	admin.Put("/pengguna/update-password", penggunaHandler.ChangePassword)
	admin.Delete("/pengguna/delete", penggunaHandler.Delete)
	admin.Post("/pengguna/reset-password", penggunaHandler.ResetPassword)

	// Produk routes

	// Satuan routes
	admin.Post("/satuan", satuanHandler.GetAll)
	admin.Post("/satuan/detail", satuanHandler.GetByID)
	admin.Post("/satuan/create", satuanHandler.Create)
	admin.Put("/satuan/update", satuanHandler.Update)
	admin.Delete("/satuan/delete", satuanHandler.Delete)
}
