package satuan_handler

import (
	"github.com/donyradjah/kasir-backend/internal/dto"
	satuan_request "github.com/donyradjah/kasir-backend/internal/request/satuan-request"
	"github.com/gofiber/fiber/v2"
)

// GetAll - POST /api/v1/satuan
// @Summary Get all satuan
// @Description Retrieve a list of all satuan
// @Tags Satuan
// @Accept json
// @Param req body satuan_request.GetAllSatuanRequest true "Request Body"
// @Success 200 {object} fiber.Map
// @Router /satuan [post]
func (h *SatuanHandler) GetAll(c *fiber.Ctx) error {
	ctx := c.Context()

	var req satuan_request.GetAllSatuanRequest

	if err := c.BodyParser(&req); err != nil {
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

	satuanList, err := h.satuanRepo.FindAll(ctx, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to retrieve satuan",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Satuan berhasil diambil",
		"data":    satuanList,
	})
}
