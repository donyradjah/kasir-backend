package satuan_handler

import (
	"database/sql"

	satuan_repository "github.com/donyradjah/kasir-backend/internal/repository/satuan-repository"
)

type SatuanHandler struct {
	satuanRepo satuan_repository.SatuanRepository
}

func NewSatuanHandler(db *sql.DB) *SatuanHandler {
	return &SatuanHandler{
		satuanRepo: satuan_repository.NewSatuanRepository(db),
	}
}
