package pengguna_handler

import (
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	pengguna_request "github.com/donyradjah/kasir-backend/internal/request/pengguna-request"
	"github.com/gofiber/fiber/v2"
)

// GetByID - POST /api/v1/pengguna/detail
// @Summary Get user by ID
// @Description Ambil detail pengguna berdasarkan ID
// @Tags Pengguna
// @Accept json
// @Param request body request.GetPenggunaByIDRequest true "User data"
// @Success 200 {object} models.Pengguna
// @Router /pengguna/detail [post]
func (h *PenggunaHandler) GetByID(c *fiber.Ctx) error {
	ctx := c.Context()

	var req pengguna_request.GetByIDPenggunaRequest

	if err := c.ParamsParser(&req); err != nil {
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

	pengguna, err := h.penggunaRepo.FindByID(ctx, uint(id))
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

	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"message": "Pengguna ditemukan",
		"data":    pengguna,
	})
}
