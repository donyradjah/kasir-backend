package satuan_repository

import (
	"context"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

func (r *satuanRepository) GetAll(ctx context.Context) ([]models.Satuan, error) {
	query := `
		SELECT id, nama, singkatan, dibuat_pada
		FROM satuan
		ORDER BY nama ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("table-satuan GetAll query: %w", err)
	}
	defer rows.Close()

	var satuans []models.Satuan
	for rows.Next() {
		var s models.SatuanSql
		err = rows.Scan(
			&s.ID,
			&s.Nama,
			&s.Singkatan,
			&s.DibuatPada,
		)
		if err != nil {
			return nil, fmt.Errorf("table-satuan GetAll scan: %w", err)
		}
		satuans = append(satuans, s.ToSatuan())
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("table-satuan GetAll rows error: %w", err)
	}

	return satuans, nil
}
