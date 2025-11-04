package kategori_repository

import (
	"context"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

// Create - Tambah kategori baru
func (r *kategoriRepository) Create(ctx context.Context, kategori *models.Kategori) (*models.Kategori, error) {
	query := `
		INSERT INTO kategori (nama, deskripsi, dibuat_pada, diperbarui_pada)
		VALUES (?, ?, NOW(), NOW())
	`

	result, err := r.db.ExecContext(ctx, query, kategori.Nama, kategori.Deskripsi)
	if err != nil {
		return nil, fmt.Errorf("table-kategori Create exec: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("table-kategori Create last insert id: %w", err)
	}

	kategori.ID = uint(id)
	return kategori, nil
}
