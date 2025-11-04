package pengguna_repository

import (
	"context"
	"database/sql"

	"github.com/donyradjah/kasir-backend/internal/models"
)

// PenggunaRepository - Interface untuk pengguna repository
type PenggunaRepository interface {
	FindAll(ctx context.Context, limit int, offset int) ([]models.Pengguna, error)
	FindByUsername(ctx context.Context, username string) (*models.Pengguna, error)
	FindByID(ctx context.Context, id uint) (*models.Pengguna, error)
	Create(ctx context.Context, pengguna *models.Pengguna, hashedPassword string) (*models.Pengguna, error)
	Update(ctx context.Context, id uint, pengguna *models.Pengguna) error
	Delete(ctx context.Context, id uint) error
	GetAll(ctx context.Context) ([]models.Pengguna, error)

	UpdatePassword(ctx context.Context, id uint, password string) error
}

// penggunaRepository - Implementasi dari PenggunaRepository
type penggunaRepository struct {
	db *sql.DB
}

// NewPenggunaRepository - Constructor untuk repository
func NewPenggunaRepository(db *sql.DB) PenggunaRepository {
	return &penggunaRepository{db: db}
}
