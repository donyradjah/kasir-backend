package kategori_handler

import (
	"database/sql"

	"github.com/donyradjah/kasir-backend/internal/repository/kategori-repository"
)

type KategoriHandler struct {
	kategoriRepo kategori_repository.KategoriRepository
}

func NewKategoriHandler(db *sql.DB) *KategoriHandler {
	return &KategoriHandler{
		kategoriRepo: kategori_repository.NewKategoriRepository(db),
	}
}
