package pengguna_repository

import (
	"context"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

// Update - Update pengguna
func (r *penggunaRepository) Update(ctx context.Context, id uint, pengguna *models.Pengguna) error {
	query := `
		UPDATE pengguna
		SET nama_lengkap = ?, peran = ?, diperbarui_pada = NOW()
		WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, query, pengguna.NamaLengkap, pengguna.Peran, id)

	if err != nil {
		return fmt.Errorf("table-pengguna Update exec: %w", err)
	}

	return nil
}
