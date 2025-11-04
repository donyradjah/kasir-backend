package pengguna_repository

import (
	"context"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

// FindAll - Ambil semua pengguna dengan pagination
func (r *penggunaRepository) FindAll(ctx context.Context, limit int, offset int) ([]models.Pengguna, error) {
	query := `
		SELECT id, nama_pengguna, nama_lengkap, peran, dibuat_pada, diperbarui_pada
		FROM pengguna
		ORDER BY dibuat_pada DESC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("table-pengguna FindAll query: %w", err)
	}
	defer rows.Close()

	var penggunaList []models.Pengguna
	for rows.Next() {
		var p models.PenggunaSql
		err = rows.Scan(
			&p.ID,
			&p.NamaPengguna,
			&p.NamaLengkap,
			&p.Peran,
			&p.DibuatPada,
			&p.DiperbaruiPada,
		)
		if err != nil {
			return nil, fmt.Errorf("table-pengguna FindAll scan: %w", err)
		}

		pengguna := p.ToPengguna()
		penggunaList = append(penggunaList, pengguna)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("table-pengguna FindAll rows error: %w", err)
	}

	return penggunaList, nil
}
