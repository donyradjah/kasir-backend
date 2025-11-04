package kategori_repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

// FindByID - Ambil kategori berdasarkan ID
func (r *kategoriRepository) FindByID(ctx context.Context, id uint) (*models.Kategori, error) {
	query := `
		SELECT id, nama, deskripsi, dibuat_pada, diperbarui_pada
		FROM kategori
		WHERE id = ?
		LIMIT 1
	`

	var k models.KategoriSql
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&k.ID,
		&k.Nama,
		&k.Deskripsi,
		&k.DibuatPada,
		&k.DiperbaruiPada,
	)
	if err == sql.ErrNoRows {
		return nil, nil // Kategori tidak ditemukan
	}
	if err != nil {
		return nil, fmt.Errorf("table-kategori FindByID query: %w", err)
	}

	kategori := k.ToKategori()
	return &kategori, nil
}
