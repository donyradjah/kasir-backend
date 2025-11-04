package kategori_repository

import (
	"context"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

// FindAll - Ambil semua kategori dengan pagination
func (r *kategoriRepository) FindAll(ctx context.Context, limit int, offset int) ([]models.Kategori, error) {
	query := `
		SELECT id, nama, deskripsi, dibuat_pada, diperbarui_pada
		FROM kategori
		ORDER BY dibuat_pada DESC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("table-kategori FindAll query: %w", err)
	}
	defer rows.Close()

	var kategoriList []models.Kategori
	for rows.Next() {
		var k models.KategoriSql
		err = rows.Scan(
			&k.ID,
			&k.Nama,
			&k.Deskripsi,
			&k.DibuatPada,
			&k.DiperbaruiPada,
		)
		if err != nil {
			return nil, fmt.Errorf("table-kategori FindAll scan: %w", err)
		}
		kategoriList = append(kategoriList, k.ToKategori())
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("table-kategori FindAll rows error: %w", err)
	}

	return kategoriList, nil
}
