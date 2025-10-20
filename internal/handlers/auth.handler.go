package handlers

import (
	"database/sql"
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	"github.com/donyradjah/kasir-backend/internal/middleware"
	"github.com/donyradjah/kasir-backend/internal/repository"
	"github.com/donyradjah/kasir-backend/internal/request/auth-request"
	password_helper "github.com/donyradjah/kasir-backend/pkg/helper/password-helper"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	penggunaRepo repository.PenggunaRepository
}

func NewAuthHandler(db *sql.DB) *AuthHandler {
	return &AuthHandler{
		penggunaRepo: repository.NewPenggunaRepository(db),
	}
}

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

	check := password_helper.CheckPassword(req.Password, pengguna.KataSandi)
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
