package satuan_repository

import (
	"context"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

func (r *satuanRepository) Create(ctx context.Context, satuan *models.Satuan) (*models.Satuan, error) {
	query := `
		INSERT INTO satuan (nama, singkatan, dibuat_pada)
		VALUES (?, ?, NOW())
	`

	result, err := r.db.ExecContext(ctx, query, satuan.Nama, satuan.Singkatan)
	if err != nil {
		return nil, fmt.Errorf("table-satuan Create exec: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("table-satuan Create last insert id: %w", err)
	}

	return r.FindByID(ctx, uint(id))
}
