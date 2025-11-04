package satuan_repository

import (
	"context"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

func (r *satuanRepository) Update(ctx context.Context, id uint, satuan *models.Satuan) error {
	query := `
		UPDATE satuan
		SET nama = ?, singkatan = ?
		WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, query, satuan.Nama, satuan.Singkatan, id)
	if err != nil {
		return fmt.Errorf("table-satuan Update exec: %w", err)
	}

	return nil
}
