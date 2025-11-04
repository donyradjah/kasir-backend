package pengguna_handler

import (
	"database/sql"

	"github.com/donyradjah/kasir-backend/internal/repository/pengguna-repository"
)

type PenggunaHandler struct {
	penggunaRepo pengguna_repository.PenggunaRepository
}

func NewPenggunaHandler(db *sql.DB) *PenggunaHandler {
	return &PenggunaHandler{
		penggunaRepo: pengguna_repository.NewPenggunaRepository(db),
	}
}
