package pengguna_repository

import (
	"context"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

// GetAll - Ambil semua pengguna
func (r *penggunaRepository) GetAll(ctx context.Context) ([]models.Pengguna, error) {
	query := `
		SELECT id, nama_pengguna, kata_sandi, nama_lengkap, peran, dibuat_pada, diperbarui_pada
		FROM pengguna
		ORDER BY dibuat_pada DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("table-pengguna GetAll query: %w", err)
	}
	defer rows.Close()

	var penggunaList []models.Pengguna
	for rows.Next() {
		var p models.PenggunaSql
		err := rows.Scan(
			&p.ID,
			&p.NamaPengguna,
			&p.KataSandi,
			&p.NamaLengkap,
			&p.Peran,
			&p.DibuatPada,
			&p.DiperbaruiPada,
		)
		if err != nil {
			return nil, fmt.Errorf("table-pengguna GetAll scan: %w", err)
		}

		pengguna := p.ToPengguna()
		pengguna.KataSandi = "" // Jangan return password
		penggunaList = append(penggunaList, pengguna)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("table-pengguna GetAll rows error: %w", err)
	}

	return penggunaList, nil
}
