package kategori_repository

import (
	"context"
	"fmt"
)

// Delete - Hapus kategori berdasarkan ID
func (r *kategoriRepository) Delete(ctx context.Context, id uint) error {
	query := `
		DELETE FROM kategori
		WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("table-kategori Delete exec: %w", err)
	}

	return nil
}
