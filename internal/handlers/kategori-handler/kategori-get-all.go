package kategori_handler

import (
	"fmt"
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	kategori_request "github.com/donyradjah/kasir-backend/internal/request/kategori-request"
	"github.com/gofiber/fiber/v2"
)

// GetAll - POST /api/v1/kategori
// @Summary Get all categories
// @Description Retrieve a list of all categories
// @Tags Kategori
// @Accept json
// @Param req body kategori_request.GetAllKategoriRequest true "Request Body"
// @Success 200 {object} fiber.Map
// @Router /kategori [post]
func (h *KategoriHandler) GetAll(c *fiber.Ctx) error {
	ctx := c.Context()

	var req kategori_request.GetAllKategoriRequest

	if err := c.BodyParser(&req); err != nil {
		log.Println(fmt.Errorf("kategori-handler GetAll BodyParser: %w", err))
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

	page := req.Page
	limit := req.Limit

	offset := (page - 1) * limit

	kategoriList, err := h.kategoriRepo.FindAll(ctx, limit, offset)
	if err != nil {
		log.Println(fmt.Errorf("kategori-handler GetAll FindAll: %w", err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to retrieve categories",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Kategori berhasil diambil",
		"data":    kategoriList,
	})
}
