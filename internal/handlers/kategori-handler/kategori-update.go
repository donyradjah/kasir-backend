package kategori_handler

import (
	"fmt"
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	kategori_request "github.com/donyradjah/kasir-backend/internal/request/kategori-request"
	"github.com/gofiber/fiber/v2"
)

// Update - PUT /api/v1/kategori/update
// @Summary Update an existing category
// @Description Update the details of an existing category
// @Tags Kategori
// @Accept json
// @Param req body kategori_request.UpdateKategoriRequest true "Request Body"
// @Success 200 {object} fiber.Map
// @Router /kategori/update [put]
func (h *KategoriHandler) Update(c *fiber.Ctx) error {
	ctx := c.Context()

	var req kategori_request.UpdateKategoriRequest

	if err := c.BodyParser(&req); err != nil {
		log.Println(fmt.Errorf("kategori-handler Update BodyParser: %w", err))
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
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

	kategori, err := h.kategoriRepo.FindByID(ctx, id)
	if err != nil {
		log.Println(fmt.Errorf("kategori-handler Update FindByID: %w", err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to retrieve category",
		})
	}

	if kategori == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"success": false,
			"message": "Category not found",
		})
	}

	kategori.Nama = req.Nama
	kategori.Deskripsi = req.Deskripsi

	err = h.kategoriRepo.Update(ctx, id, kategori)
	if err != nil {
		log.Println(fmt.Errorf("kategori-handler Update Update: %w", err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to update category",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Category updated successfully",
		"data":    kategori,
	})
}
