package produk_repository

import (
	"context"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

func (r *produkRepository) FindAll(ctx context.Context, limit int, offset int) ([]models.Produk, error) {
	query := `SELECT id, kode, nama, id_kategori, id_satuan_dasar, harga_jual, stok, stok_minimum, aktif, dibuat_pada, diperbarui_pada FROM produk LIMIT ? OFFSET ?`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("table-produk FindAll query: %w", err)
	}
	defer rows.Close()

	var produks []models.Produk
	for rows.Next() {
		var produk models.ProdukSql
		err = rows.Scan(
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
		if err != nil {
			return nil, fmt.Errorf("table-produk FindAll scan: %w", err)
		}
		produks = append(produks, produk.ToProduk())
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("table-produk FindAll rows error: %w", err)
	}

	return produks, nil

}
