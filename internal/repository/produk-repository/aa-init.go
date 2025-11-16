package produk_repository

import (
	"context"
	"database/sql"

	"github.com/donyradjah/kasir-backend/internal/models"
)

// ProdukRepository - Interface untuk produk repository
type ProdukRepository interface {
	CreateProdukBaru(ctx context.Context, IDKategori, IDSatuan, StokAwal, StokMinimum, HargaJual, HargaBeliStokAwal, IDPengguna uint, KodeProduk, NamaProduk string) (*models.Produk, error)
	FindAll(ctx context.Context, limit int, offset int) ([]models.Produk, error)
	FindByID(ctx context.Context, ID uint) (*models.Produk, error)
}

// produkRepository - Implementasi dari ProdukRepository
type produkRepository struct {
	db *sql.DB
}

// NewProdukRepository - Constructor untuk repository
func NewProdukRepository(db *sql.DB) ProdukRepository {
	return &produkRepository{db: db}
}
