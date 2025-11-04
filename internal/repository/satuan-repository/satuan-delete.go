package satuan_repository

import (
	"context"
	"fmt"
)

func (r *satuanRepository) Delete(ctx context.Context, id uint) error {
	query := `
		DELETE FROM satuan
		WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("table-satuan Delete exec: %w", err)
	}
	return nil
}
