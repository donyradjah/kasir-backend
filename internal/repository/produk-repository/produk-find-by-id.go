package produk_repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

func (r *produkRepository) FindByID(ctx context.Context, id uint) (*models.Produk, error) {
	query := `
		SELECT id, kode, nama, id_kategori, id_satuan_dasar, harga_jual, stok, stok_minimum, aktif, dibuat_pada, diperbarui_pada
		FROM produk
		WHERE id = ?`

	var produk models.ProdukSql
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&produk.ID,
		&produk.Kode,
		&produk.Nama,
		&produk.IDKategori,
		&produk.IDSatuanDasar,
		&produk.HargaJual,
		&produk.Stok,
		&produk.StokMinimum,
		&produk.Aktif,
		&produk.DibuatPada,
		&produk.DiperbaruiPada,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("table-produk FindByID scan: %w", err)
	}

	result := produk.ToProduk()
	return &result, nil
}
