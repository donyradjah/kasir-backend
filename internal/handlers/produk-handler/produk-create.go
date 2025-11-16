package produk_handler

import (
	"github.com/donyradjah/kasir-backend/internal/dto"
	produk_request "github.com/donyradjah/kasir-backend/internal/request/produk-request"
	"github.com/gofiber/fiber/v2"
)

// Create - POST /api/v1/produk/create
// @Summary Create new product
// @Description Buat produk baru
// @Tags Produk
// @Accept json
// @Param request body request.CreateProdukRequest true "Product data"
// @Success 201 {object} models.Produk
// @Router /produk/create [post]
func (h *ProdukHandler) Create(c *fiber.Ctx) error {
	ctx := c.Context()

	var req produk_request.CreateProdukBaruRequest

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

	IDPengguna := c.Locals("user_id").(uint)

	produk, err := h.produkRepo.CreateProdukBaru(ctx, req.IDKategori, req.IDSatuanDasar, req.StokAwal, req.StokMinimum, req.HargaJual, req.HargaBeliStokAwal, IDPengguna, req.KodeProduk, req.NamaProduk)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal membuat produk baru",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"message": "Produk baru berhasil dibuat",
		"data":    produk,
	})
}
