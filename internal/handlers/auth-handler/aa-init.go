package auth_handler

import (
	"database/sql"

	"github.com/donyradjah/kasir-backend/internal/repository/pengguna-repository"
)

type AuthHandler struct {
	penggunaRepo pengguna_repository.PenggunaRepository
}

func NewAuthHandler(db *sql.DB) *AuthHandler {
	return &AuthHandler{
		penggunaRepo: pengguna_repository.NewPenggunaRepository(db),
	}
}
