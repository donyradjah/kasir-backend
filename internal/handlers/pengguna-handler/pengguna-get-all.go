package pengguna_handler

import (
	"fmt"
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	pengguna_request "github.com/donyradjah/kasir-backend/internal/request/pengguna-request"
	"github.com/gofiber/fiber/v2"
)

// GetAll - POST /api/v1/pengguna
// @Summary Get all user
// @Description Ambil semua pengguna
// @Tags Pengguna
// @Accept json
// @Param request body request.GetAllPenggunaRequest true "User data"
// @Success 200 {object} fiber.Map
// @Router /pengguna [post]
func (h *PenggunaHandler) GetAll(c *fiber.Ctx) error {
	ctx := c.Context()

	var req pengguna_request.GetAllPenggunaRequest

	if err := c.BodyParser(&req); err != nil {
		log.Println(fmt.Errorf("pengguna-handler GetAll BodyParser: %w", err))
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

	page := req.Page
	limit := req.Limit

	// Hitung offset untuk pagination
	offset := (page - 1) * limit

	penggunaList, err := h.penggunaRepo.FindAll(ctx, limit, offset)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengambil data pengguna",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"message": "Berhasil mengambil data pengguna",
		"data":    penggunaList,
	})
}
