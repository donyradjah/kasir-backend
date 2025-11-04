package pengguna_repository

import (
	"context"
	"fmt"
)

// Delete - Hapus pengguna
func (r *penggunaRepository) Delete(ctx context.Context, id uint) error {
	query := `DELETE FROM pengguna WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("table-pengguna Delete exec: %w", err)
	}

	return nil
}
