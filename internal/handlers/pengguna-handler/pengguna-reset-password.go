package pengguna_handler

import (
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	"github.com/donyradjah/kasir-backend/internal/middleware"
	pengguna_request "github.com/donyradjah/kasir-backend/internal/request/pengguna-request"
	password_helper "github.com/donyradjah/kasir-backend/pkg/helper/password-helper"
	"github.com/gofiber/fiber/v2"
)

// ResetPassword - POST /api/v1/pengguna/:id/reset-password
// @Summary Reset user password
// @Description Atur ulang kata sandi pengguna ke nilai default
// @Tags Pengguna
// @Param request body request.ResetPasswordRequest true "User data"
// @Success 200 {object} fiber.Map
// @Router /pengguna/{id}/reset-password [post]
func (h *PenggunaHandler) ResetPassword(c *fiber.Ctx) error {
	ctx := c.Context()

	var req pengguna_request.ResetPasswordRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request payload",
		})
	}

	peran := c.Locals("peran").(string)
	if peran != middleware.KasirRole {
		req.ID = c.Locals("user_id").(uint)
	}

	if errValidate := dto.Validate(&req); errValidate != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": errValidate.Message,
			"error":   errValidate.Errors,
		})
	}

	id := req.ID

	pengguna, err := h.penggunaRepo.FindByID(ctx, id)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Internal server error",
		})
	}

	if pengguna == nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"message": "Pengguna tidak ditemukan",
		})
	}

	// randomly generate 8 character
	defaultPassword := "default123" // In real application, generate a random password

	encSandi, err := password_helper.HashPassword(defaultPassword)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengenkripsi kata sandi",
		})
	}

	err = h.penggunaRepo.UpdatePassword(ctx, id, encSandi)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengatur ulang kata sandi",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"success":          true,
		"message":          "Kata sandi berhasil diatur ulang",
		"default_password": defaultPassword,
	})
}
