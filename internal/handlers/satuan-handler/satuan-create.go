package satuan_handler

import (
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	"github.com/donyradjah/kasir-backend/internal/models"
	satuan_request "github.com/donyradjah/kasir-backend/internal/request/satuan-request"
	"github.com/gofiber/fiber/v2"
)

// Create = POSt /api/v1/satuan/create
// @Summary Create new satuan
// @Description Buat satuan baru
// @Tags Satuan
// @Accept json
// @Param request body satuan_request.CreateSatuanRequest true "Satuan data"
// @Success 201 {object} models.Satuan
// @Router /satuan [post]
func (h *SatuanHandler) Create(c *fiber.Ctx) error {
	ctx := c.Context()

	var req satuan_request.CreateSatuanRequest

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

	newSatuan := &models.Satuan{
		Nama:      req.Nama,
		Singkatan: req.Singkatan,
	}

	createdSatuan, err := h.satuanRepo.Create(ctx, newSatuan)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Failed to create satuan",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"message": "Satuan berhasil dibuat",
		"data":    createdSatuan,
	})
}
