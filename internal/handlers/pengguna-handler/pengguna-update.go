package pengguna_handler

import (
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	"github.com/donyradjah/kasir-backend/internal/middleware"
	pengguna_request "github.com/donyradjah/kasir-backend/internal/request/pengguna-request"
	"github.com/gofiber/fiber/v2"
)

// Update - PUT /api/v1/pengguna/update
// @Summary Update user
// @Description Update data pengguna
// @Tags Pengguna
// @Accept json
// @Param request body request.UpdatePenggunaRequest true "User data"
// @Success 200 {object} models.Pengguna
// @Router /pengguna/update [put]
func (h *PenggunaHandler) Update(c *fiber.Ctx) error {
	ctx := c.Context()

	var req pengguna_request.UpdatePenggunaRequest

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

	if pengguna.NamaPengguna != req.NamaPengguna {
		existingPengguna, err := h.penggunaRepo.FindByUsername(ctx, req.NamaPengguna)
		if err != nil {
			log.Println(err)
			return c.Status(500).JSON(fiber.Map{
				"success": false,
				"message": "Gagal memeriksa username",
			})
		}

		if existingPengguna != nil {
			return c.Status(400).JSON(fiber.Map{
				"success": false,
				"message": "Nama pengguna sudah digunakan",
				"error": []fiber.Map{
					fiber.Map{
						"field":   "nama_pengguna",
						"message": "Nama pengguna sudah digunakan",
						"value":   req.NamaPengguna,
					},
				},
			})
		}

		pengguna.NamaPengguna = req.NamaPengguna
	}

	pengguna.NamaLengkap = req.NamaLengkap
	pengguna.Peran = req.Peran

	err = h.penggunaRepo.Update(ctx, uint(id), pengguna)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal memperbarui pengguna",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"message": "Pengguna berhasil diperbarui",
		"data":    pengguna,
	})
}
