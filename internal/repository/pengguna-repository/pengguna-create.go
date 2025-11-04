package pengguna_repository

import (
	"context"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

// Create - Buat pengguna baru
func (r *penggunaRepository) Create(ctx context.Context, pengguna *models.Pengguna, hashedPassword string) (*models.Pengguna, error) {
	query := `
		INSERT INTO pengguna (nama_pengguna, kata_sandi, nama_lengkap, peran, dibuat_pada, diperbarui_pada)
		VALUES (?, ?, ?, ?, NOW(), NOW())
	`

	result, err := r.db.ExecContext(ctx, query, pengguna.NamaPengguna, hashedPassword, pengguna.NamaLengkap, pengguna.Peran)
	if err != nil {
		return nil, fmt.Errorf("table-pengguna Create exec: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("table-pengguna Create last insert id: %w", err)
	}

	return r.FindByID(ctx, uint(id))
}
