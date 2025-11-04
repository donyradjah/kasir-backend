package kategori_repository

import (
	"context"
	"database/sql"

	"github.com/donyradjah/kasir-backend/internal/models"
)

// KatergoriRepository - Interface untuk kategori repository
type KategoriRepository interface {
	FindAll(ctx context.Context, limit int, offset int) ([]models.Kategori, error)
	FindByID(ctx context.Context, id uint) (*models.Kategori, error)
	Create(ctx context.Context, kategori *models.Kategori) (*models.Kategori, error)
	Update(ctx context.Context, id uint, kategori *models.Kategori) error
	Delete(ctx context.Context, id uint) error
}

// kategoriRepository - Implementasi dari KategoriRepository
type kategoriRepository struct {
	db *sql.DB
}

// NewKategoriRepository - Constructor untuk repository
func NewKategoriRepository(db *sql.DB) KategoriRepository {
	return &kategoriRepository{db: db}
}
