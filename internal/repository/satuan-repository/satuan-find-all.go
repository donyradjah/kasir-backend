package satuan_repository

import (
	"context"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

// FindAll - Mengambil semua data satuan dengan pagination
func (r *satuanRepository) FindAll(ctx context.Context, limit int, offset int) ([]models.Satuan, error) {
	query := `
		SELECT id, nama, singkatan, dibuat_pada
		FROM satuan
		ORDER BY nama asc
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("table-satuan FindAll query: %w", err)
	}
	defer rows.Close()

	var satuanList []models.Satuan
	for rows.Next() {
		var s models.SatuanSql
		err = rows.Scan(
			&s.ID,
			&s.Nama,
			&s.Singkatan,
			&s.DibuatPada,
		)
		if err != nil {
			return nil, fmt.Errorf("table-satuan FindAll scan: %w", err)
		}

		satuanList = append(satuanList, s.ToSatuan())
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("table-satuan FindAll rows error: %w", err)
	}

	return satuanList, nil
}
