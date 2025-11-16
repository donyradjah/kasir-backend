package produk_handler

import (
	"database/sql"

	produk_repository "github.com/donyradjah/kasir-backend/internal/repository/produk-repository"
)

type ProdukHandler struct {
	produkRepo produk_repository.ProdukRepository
}

func NewProdukHandler(db *sql.DB) *ProdukHandler {
	return &ProdukHandler{
		produkRepo: produk_repository.NewProdukRepository(db),
	}
}
