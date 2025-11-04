package pengguna_repository

import (
	"context"
	"fmt"
)

// UpdatePassword - Update kata sandi pengguna
func (r *penggunaRepository) UpdatePassword(ctx context.Context, id uint, password string) error {
	query := `
		UPDATE pengguna
		SET kata_sandi = ?, diperbarui_pada = NOW()
		WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, query, password, id)
	if err != nil {
		return fmt.Errorf("table-pengguna UpdatePassword exec: %w", err)
	}

	return nil
}
