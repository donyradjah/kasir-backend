package satuan_handler

import (
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	satuan_request "github.com/donyradjah/kasir-backend/internal/request/satuan-request"
	"github.com/gofiber/fiber/v2"
)

// Delete - DELETE /api/v1/satuan/delete
// @Summary Delete satuan
// @Description Hapus satuan berdasarkan ID
// @Tags Satuan
// @Param request body satuan_request.DeleteSatuanRequest true "Satuan data"
// @Success 200 {object} fiber.Map
// @Router /satuan/delete [delete]
func (h *SatuanHandler) Delete(c *fiber.Ctx) error {
	ctx := c.Context()

	var req satuan_request.DeleteSatuanRequest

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

	satuan, err := h.satuanRepo.FindByID(ctx, id)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Internal server error",
		})
	}

	if satuan == nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"message": "Satuan tidak ditemukan",
		})
	}

	err = h.satuanRepo.Delete(ctx, id)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Internal server error",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"message": "Satuan berhasil dihapus",
	})
}
