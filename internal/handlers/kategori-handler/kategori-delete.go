package kategori_handler

import (
	"fmt"
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	kategori_request "github.com/donyradjah/kasir-backend/internal/request/kategori-request"
	"github.com/gofiber/fiber/v2"
)

// Delete - DELETE /api/v1/kategori/delete
// @Summary Delete a category
// @Description Delete a category by its ID
// @Tags Kategori
// @Accept json
// @Param req body kategori_request.DeleteKategoriRequest true "Request Body"
// @Success 200 {object} fiber.Map
// @Router /kategori/delete [delete]
func (h *KategoriHandler) Delete(c *fiber.Ctx) error {
	ctx := c.Context()

	var req kategori_request.DeleteKategoriRequest

	if err := c.BodyParser(&req); err != nil {
		log.Println(fmt.Errorf("kategori-handler Delete BodyParser: %w", err))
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
		log.Println(fmt.Errorf("kategori-handler Delete FindByID: %w", err))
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

	err = h.kategoriRepo.Delete(ctx, id)
	if err != nil {
		log.Println(fmt.Errorf("kategori-handler Delete Delete: %w", err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to delete category",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Category deleted successfully",
	})
}
