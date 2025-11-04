package kategori_repository

import (
	"context"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

// Update - Perbarui data kategori
func (r *kategoriRepository) Update(ctx context.Context, id uint, kategori *models.Kategori) error {
	query := `
		UPDATE kategori
		SET nama = ?, deskripsi = ?, diperbarui_pada = NOW()
		WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, query, kategori.Nama, kategori.Deskripsi, id)
	if err != nil {
		return fmt.Errorf("table-kategori Update exec: %w", err)
	}

	return nil
}
