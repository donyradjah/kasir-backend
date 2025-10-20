package handlers

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/donyradjah/kasir-backend/internal/dto"
	"github.com/donyradjah/kasir-backend/internal/middleware"
	"github.com/donyradjah/kasir-backend/internal/models"
	"github.com/donyradjah/kasir-backend/internal/repository"
	pengguna_request "github.com/donyradjah/kasir-backend/internal/request/pengguna-request"
	password_helper "github.com/donyradjah/kasir-backend/pkg/helper/password-helper"
	"github.com/gofiber/fiber/v2"
)

type PenggunaHandler struct {
	penggunaRepo repository.PenggunaRepository
}

func NewPenggunaHandler(db *sql.DB) *PenggunaHandler {
	return &PenggunaHandler{
		penggunaRepo: repository.NewPenggunaRepository(db),
	}
}

// Add PenggunaHandler methods here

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
		"data":    penggunaList,
	})
}

// GetByID - POST /api/v1//pengguna/detail
// @Summary Get user by ID
// @Description Ambil detail pengguna berdasarkan ID
// @Tags Pengguna
// @Accept json
// @Param request body request.GetPenggunaByIDRequest true "User data"
// @Success 200 {object} models.Pengguna
// @Router /pengguna/{id} [get]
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

// Create - POST /api/v1/pengguna/create
// @Summary Create new user
// @Description Buat pengguna baru
// @Tags Pengguna
// @Accept json
// @Param request body request.CreatePenggunaRequest true "User data"
// @Success 201 {object} models.Pengguna
// @Router /pengguna [post]
func (h *PenggunaHandler) Create(c *fiber.Ctx) error {
	ctx := c.Context()

	var req pengguna_request.CreatePenggunaRequest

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

	pengguna, err := h.penggunaRepo.FindByUsername(ctx, req.NamaPengguna)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal memeriksa username",
		})
	}

	if pengguna != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Nama pengguna sudah digunakan",
			"error": []fiber.Map{
				{
					"field":   "nama_pengguna",
					"message": "Nama pengguna sudah digunakan",
					"value":   req.NamaPengguna,
				},
			},
		})
	}

	encSandi, err := password_helper.HashPassword(req.KataSandi)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengenkripsi kata sandi",
		})
	}

	newPengguna := &models.Pengguna{
		NamaPengguna: req.NamaPengguna,
		NamaLengkap:  req.NamaLengkap,
		Peran:        req.Peran,
	}

	createdPengguna, err := h.penggunaRepo.Create(ctx, newPengguna, encSandi)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal membuat pengguna",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"message": "Pengguna berhasil dibuat",
		"data":    createdPengguna,
	})
}

// Update - PUT /api/v1/pengguna/update
// @Summary Update user
// @Description Update data pengguna
// @Tags Pengguna
// @Accept json
// @Param request body request.UpdatePenggunaRequest true "User data"
// @Success 200 {object} models.Pengguna
// @Router /pengguna/{id} [put]
func (h *PenggunaHandler) Update(c *fiber.Ctx) error {
	ctx := c.Context()

	var req pengguna_request.UpdatePenggunaRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request payload",
		})
	}

	peran := c.Locals("peran").(string)
	if peran != middleware.KasirRole {
		req.ID = uint(c.Locals("user_id").(float64))
	}

	if errValidate := dto.Validate(&req); errValidate != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": errValidate.Message,
			"error":   errValidate.Errors,
		})
	}

	id := req.ID

	pengguna, err := h.penggunaRepo.FindByID(ctx, id)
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

	if pengguna.NamaPengguna != req.NamaPengguna {
		existingPengguna, err := h.penggunaRepo.FindByUsername(ctx, req.NamaPengguna)
		if err != nil {
			log.Println(err)
			return c.Status(500).JSON(fiber.Map{
				"success": false,
				"message": "Gagal memeriksa username",
			})
		}

		if existingPengguna != nil {
			return c.Status(400).JSON(fiber.Map{
				"success": false,
				"message": "Nama pengguna sudah digunakan",
				"error": []fiber.Map{
					fiber.Map{
						"field":   "nama_pengguna",
						"message": "Nama pengguna sudah digunakan",
						"value":   req.NamaPengguna,
					},
				},
			})
		}

		pengguna.NamaPengguna = req.NamaPengguna
	}

	pengguna.NamaLengkap = req.NamaLengkap
	pengguna.Peran = req.Peran

	err = h.penggunaRepo.Update(ctx, uint(id), pengguna)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal memperbarui pengguna",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"message": "Pengguna berhasil diperbarui",
		"data":    pengguna,
	})
}

// ChangePassword - PATCH /api/v1/pengguna/update-password
// @Summary Change user password
// @Description Ubah kata sandi pengguna
// @Tags Pengguna
// @Accept json
// @Param request body request.ChangePasswordRequest true "Password data"
// @Success 200 {object} fiber.Map
// @Router /pengguna/{id}/password [patch]
func (h *PenggunaHandler) ChangePassword(c *fiber.Ctx) error {
	ctx := c.Context()

	var req pengguna_request.ChangePasswordRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request payload",
		})
	}

	peran := c.Locals("peran").(string)
	if peran != middleware.KasirRole {
		req.ID = uint(c.Locals("user_id").(float64))
	}

	if errValidate := dto.Validate(&req); errValidate != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": errValidate.Message,
			"error":   errValidate.Errors,
		})
	}

	id := req.ID

	pengguna, err := h.penggunaRepo.FindByID(ctx, id)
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

	// Periksa kata sandi lama
	if !password_helper.CheckPassword(req.KataSandiLama, pengguna.KataSandi) {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Kata sandi lama tidak sesuai",
		})
	}

	encSandi, err := password_helper.HashPassword(req.KataSandiBaru)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengenkripsi kata sandi",
		})
	}

	err = h.penggunaRepo.UpdatePassword(ctx, id, encSandi)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal memperbarui kata sandi",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"message": "Kata sandi berhasil diperbarui",
	})
}

// Delete - DELETE /api/v1/pengguna/delete
// @Summary Delete user
// @Description Hapus pengguna berdasarkan ID
// @Tags Pengguna
// @Param request body request.DeletePenggunaRequest true "User data"
// @Success 200 {object} fiber.Map
// @Router /pengguna/{id} [delete]
func (h *PenggunaHandler) Delete(c *fiber.Ctx) error {
	ctx := c.Context()

	var req pengguna_request.DeletePenggunaRequest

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

	id := req.ID

	pengguna, err := h.penggunaRepo.FindByID(ctx, id)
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

	err = h.penggunaRepo.Delete(ctx, id)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal menghapus pengguna",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"message": "Pengguna berhasil dihapus",
	})
}

// ResetPassword - POST /api/v1/pengguna/:id/reset-password
// @Summary Reset user password
// @Description Atur ulang kata sandi pengguna ke nilai default
// @Tags Pengguna
// @Param request body request.ResetPasswordRequest true "User data"
// @Success 200 {object} fiber.Map
// @Router /pengguna/{id}/reset-password [post]
func (h *PenggunaHandler) ResetPassword(c *fiber.Ctx) error {
	ctx := c.Context()

	var req pengguna_request.ResetPasswordRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request payload",
		})
	}

	peran := c.Locals("peran").(string)
	if peran != middleware.KasirRole {
		req.ID = uint(c.Locals("user_id").(float64))
	}

	if errValidate := dto.Validate(&req); errValidate != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": errValidate.Message,
			"error":   errValidate.Errors,
		})
	}

	id := req.ID

	pengguna, err := h.penggunaRepo.FindByID(ctx, id)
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

	// randomly generate 8 character
	defaultPassword := "default123" // In real application, generate a random password

	encSandi, err := password_helper.HashPassword(defaultPassword)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengenkripsi kata sandi",
		})
	}

	err = h.penggunaRepo.UpdatePassword(ctx, id, encSandi)
	if err != nil {
		log.Println(err)
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengatur ulang kata sandi",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"success":          true,
		"message":          "Kata sandi berhasil diatur ulang",
		"default_password": defaultPassword,
	})
}
