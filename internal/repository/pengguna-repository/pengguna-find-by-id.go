package pengguna_repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

// FindByID - Cari pengguna berdasarkan ID
func (r *penggunaRepository) FindByID(ctx context.Context, id uint) (*models.Pengguna, error) {
	query := `
		SELECT id, nama_pengguna,  kata_sandi, nama_lengkap, peran, dibuat_pada, diperbarui_pada
		FROM pengguna
		WHERE id = ?
		LIMIT 1
	`

	var p models.PenggunaSql
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID,
		&p.NamaPengguna,
		&p.KataSandi,
		&p.NamaLengkap,
		&p.Peran,
		&p.DibuatPada,
		&p.DiperbaruiPada,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil // Pengguna tidak ditemukan
	}

	if err != nil {
		return nil, fmt.Errorf("table-pengguna FindByID: %w", err)
	}

	pengguna := p.ToPengguna()
	return &pengguna, nil
}
