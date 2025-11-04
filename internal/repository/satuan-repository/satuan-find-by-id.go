package satuan_repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/donyradjah/kasir-backend/internal/models"
)

func (r *satuanRepository) FindByID(ctx context.Context, id uint) (*models.Satuan, error) {
	query := `
		SELECT id, nama, singkatan, dibuat_pada
		FROM satuan
		WHERE id = ?
		LIMIT 1
	`

	var s models.SatuanSql
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&s.ID,
		&s.Nama,
		&s.Singkatan,
		&s.DibuatPada,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil // Satuan tidak ditemukan
	}

	if err != nil {
		return nil, nil // Satuan tidak ditemukan
	}

	satuan := s.ToSatuan()
	return &satuan, nil
}
