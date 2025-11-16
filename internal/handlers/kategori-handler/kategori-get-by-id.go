package kategori_handler

import (
	"fmt"
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	kategori_request "github.com/donyradjah/kasir-backend/internal/request/kategori-request"
	"github.com/gofiber/fiber/v2"
)

// GetByID - POST /api/v1/kategori/detail
// @Summary Get category by ID
// @Description Retrieve a category by its ID
// @Tags Kategori
// @Accept json
// @Param req body kategori_request.GetKategoriByIDRequest true "Request Body"
// @Success 200 {object} fiber.Map
// @Router /kategori/detail [post]
func (h *KategoriHandler) GetByID(c *fiber.Ctx) error {
	ctx := c.Context()

	var req kategori_request.GetByIDKategoriRequest

	if err := c.BodyParser(&req); err != nil {
		log.Println(fmt.Errorf("kategori-handler GetByID BodyParser: %w", err))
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

	kategori, err := h.kategoriRepo.FindByID(ctx, req.ID)
	if err != nil {
		log.Println(fmt.Errorf("kategori-handler GetByID FindByID: %w", err))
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

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Kategori berhasil diambil",
		"data":    kategori,
	})
}
