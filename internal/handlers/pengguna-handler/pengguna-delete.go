package pengguna_handler

import (
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	pengguna_request "github.com/donyradjah/kasir-backend/internal/request/pengguna-request"
	"github.com/gofiber/fiber/v2"
)

// Delete - DELETE /api/v1/pengguna/delete
// @Summary Delete user
// @Description Hapus pengguna berdasarkan ID
// @Tags Pengguna
// @Param request body request.DeletePenggunaRequest true "User data"
// @Success 200 {object} fiber.Map
// @Router /pengguna/delete [delete]
func (h *PenggunaHandler) Delete(c *fiber.Ctx) error {
	ctx := c.Context()

	var req pengguna_request.DeletePenggunaRequest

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

	err = h.penggunaRepo.Delete(ctx, id)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal menghapus pengguna",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"message": "Pengguna berhasil dihapus",
	})
}
