package pengguna_repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

// FindByUsername - Cari pengguna berdasarkan username
func (r *penggunaRepository) FindByUsername(ctx context.Context, username string) (*models.Pengguna, error) {
	query := `
		SELECT id, nama_pengguna, kata_sandi,  nama_lengkap, peran, dibuat_pada, diperbarui_pada
		FROM pengguna
		WHERE nama_pengguna = ?
		LIMIT 1
	`

	var p models.PenggunaSql
	err := r.db.QueryRowContext(ctx, query, username).Scan(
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
		return nil, fmt.Errorf("table-pengguna FindByUsername: %w", err)
	}

	pengguna := p.ToPengguna()
	return &pengguna, nil
}
