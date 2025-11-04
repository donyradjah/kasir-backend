package kategori_handler

import (
	"fmt"
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	"github.com/donyradjah/kasir-backend/internal/models"
	kategori_request "github.com/donyradjah/kasir-backend/internal/request/kategori-request"
	"github.com/gofiber/fiber/v2"
)

// Create - POST /api/v1/kategori/create
// @Summary Create a new category
// @Description Create a new category with the provided details
// @Tags Kategori
// @Accept json
// @Param req body kategori_request.CreateKategoriRequest true "Request Body"
// @Success 201 {object} fiber.Map
// @Router /kategori/create [post]
func (h *KategoriHandler) Create(c *fiber.Ctx) error {
	ctx := c.Context()

	var req kategori_request.CreateKategoriRequest

	if err := c.BodyParser(&req); err != nil {
		log.Println(fmt.Errorf("kategori-handler Create BodyParser: %w", err))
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

	kategori := &models.Kategori{
		Nama:      req.Nama,
		Deskripsi: req.Deskripsi,
	}

	createdKategori, err := h.kategoriRepo.Create(ctx, kategori)
	if err != nil {
		log.Println(fmt.Errorf("kategori-handler Create Create: %w", err))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to create category",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    createdKategori,
	})
}
