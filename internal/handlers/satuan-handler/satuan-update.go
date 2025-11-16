package satuan_handler

import (
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	satuan_request "github.com/donyradjah/kasir-backend/internal/request/satuan-request"
	"github.com/gofiber/fiber/v2"
)

// Update - PUT /api/v1/satuan/update
// @Summary Update satuan
// @Description Update data satuan
// @Tags Satuan
// @Accept json
// @Param request body satuan_request.UpdateSatuanRequest true "Satuan data"
// @Success 200 {object} models.Satuan
// @Router /satuan/update [put]
func (h *SatuanHandler) Update(c *fiber.Ctx) error {
	ctx := c.Context()

	var req satuan_request.UpdateSatuanRequest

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

	satuan, err := h.satuanRepo.FindByID(ctx, uint(id))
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

	satuan.Nama = req.Nama
	satuan.Singkatan = req.Singkatan

	err = h.satuanRepo.Update(ctx, id, satuan)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Internal server error",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"message": "Satuan berhasil diperbarui",
		"data":    satuan,
	})
}
