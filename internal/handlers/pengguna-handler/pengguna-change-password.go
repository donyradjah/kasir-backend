package pengguna_handler

import (
	"log"
	"reflect"

	"github.com/donyradjah/kasir-backend/internal/dto"
	"github.com/donyradjah/kasir-backend/internal/middleware"
	pengguna_request "github.com/donyradjah/kasir-backend/internal/request/pengguna-request"
	password_helper "github.com/donyradjah/kasir-backend/pkg/helper/password-helper"
	"github.com/gofiber/fiber/v2"
)

// ChangePassword - PATCH /api/v1/pengguna/update-password
// @Summary Change user password
// @Description Ubah kata sandi pengguna
// @Tags Pengguna
// @Accept json
// @Param request body request.ChangePasswordRequest true "Password data"
// @Success 200 {object} fiber.Map
// @Router /pengguna/{id}/password [patch]
func (h *PenggunaHandler) ChangePassword(c *fiber.Ctx) error {
	ctx := c.Context()

	var req pengguna_request.ChangePasswordRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request payload",
		})
	}

	log.Println("Type of b:", reflect.TypeOf(c.Locals("user_id")))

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

	// Periksa kata sandi lama
	if !password_helper.VerifyPassword(req.KataSandiLama, pengguna.KataSandi) {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Kata sandi lama tidak sesuai",
		})
	}

	encSandi, err := password_helper.HashPassword(req.KataSandiBaru)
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
			"message": "Gagal memperbarui kata sandi",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"message": "Kata sandi berhasil diperbarui",
	})
}
