package auth_handler

import (
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	"github.com/donyradjah/kasir-backend/internal/middleware"
	auth_request "github.com/donyradjah/kasir-backend/internal/request/auth-request"
	password_helper "github.com/donyradjah/kasir-backend/pkg/helper/password-helper"
	"github.com/gofiber/fiber/v2"
)

// Login - POST /auth/login
// @Summary User login
// @Description Authenticate user and return JWT token
// @Tags Auth
// @Accept json
// @Param req body auth_request.LoginPayload true "Login Payload"
// @Success 200 {object} fiber.Map
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	ctx := c.Context()

	var req auth_request.LoginPayload

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request payload",
		})
	}

	if errResp := dto.Validate(&req); errResp != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": errResp.Message,
			"error":   errResp.Errors,
		})
	}

	pengguna, err := h.penggunaRepo.FindByUsername(ctx, req.Username)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Internal server error",
		})
	}

	if pengguna == nil {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"message": "User tidak ditemukan",
		})
	}

	check := password_helper.VerifyPassword(pengguna.KataSandi, req.Password)
	if !check {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"message": "Kata sandi salah",
		})
	}

	token, expiresAt, err := middleware.GenerateJWT(pengguna)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal membuat token",
			"error":   err.Error(),
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"message": "Login successful",
		"data": fiber.Map{
			"user":       pengguna,
			"token":      token,
			"expires_at": expiresAt,
		},
	})
}
