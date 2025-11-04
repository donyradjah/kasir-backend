package satuan_repository

import (
	"context"
	"database/sql"

	"github.com/donyradjah/kasir-backend/internal/models"
)

// SatuanRepository - Interface untuk satuan repository
type SatuanRepository interface {
	FindAll(ctx context.Context, limit int, offset int) ([]models.Satuan, error)
	FindByID(ctx context.Context, id uint) (*models.Satuan, error)
	Create(ctx context.Context, satuan *models.Satuan) (*models.Satuan, error)
	Update(ctx context.Context, id uint, satuan *models.Satuan) error
	Delete(ctx context.Context, id uint) error

	GetAll(ctx context.Context) ([]models.Satuan, error)
}

// satuanRepository - Implementasi dari SatuanRepository
type satuanRepository struct {
	db *sql.DB
}

// NewSatuanRepository - Constructor untuk repository
func NewSatuanRepository(db *sql.DB) SatuanRepository {
	return &satuanRepository{db: db}
}
