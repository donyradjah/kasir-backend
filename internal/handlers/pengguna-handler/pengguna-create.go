package pengguna_handler

import (
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	"github.com/donyradjah/kasir-backend/internal/models"
	pengguna_request "github.com/donyradjah/kasir-backend/internal/request/pengguna-request"
	password_helper "github.com/donyradjah/kasir-backend/pkg/helper/password-helper"
	"github.com/gofiber/fiber/v2"
)

// Create - POST /api/v1/pengguna/create
// @Summary Create new user
// @Description Buat pengguna baru
// @Tags Pengguna
// @Accept json
// @Param request body request.CreatePenggunaRequest true "User data"
// @Success 201 {object} models.Pengguna
// @Router /pengguna/create [post]
func (h *PenggunaHandler) Create(c *fiber.Ctx) error {
	ctx := c.Context()

	var req pengguna_request.CreatePenggunaRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request payload",
		})
	}

	if errValidate := dto.Validate(&req); errValidate != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": errValidate.Message,
			"error":   errValidate.Errors,
		})
	}

	pengguna, err := h.penggunaRepo.FindByUsername(ctx, req.NamaPengguna)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal memeriksa username",
		})
	}

	if pengguna != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Nama pengguna sudah digunakan",
			"error": []fiber.Map{
				{
					"field":   "nama_pengguna",
					"message": "Nama pengguna sudah digunakan",
					"value":   req.NamaPengguna,
				},
			},
		})
	}

	encSandi, err := password_helper.HashPassword(req.KataSandi)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengenkripsi kata sandi",
		})
	}

	newPengguna := &models.Pengguna{
		NamaPengguna: req.NamaPengguna,
		NamaLengkap:  req.NamaLengkap,
		Peran:        req.Peran,
	}

	createdPengguna, err := h.penggunaRepo.Create(ctx, newPengguna, encSandi)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal membuat pengguna",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"message": "Pengguna berhasil dibuat",
		"data":    createdPengguna,
	})
}
