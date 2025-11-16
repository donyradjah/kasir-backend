package produk_repository

import (
	"context"
	"fmt"

	"github.com/donyradjah/kasir-backend/internal/models"
)

func (r *produkRepository) CreateProdukBaru(ctx context.Context, IDKategori, IDSatuan, StokAwal, StokMinimum, HargaJual, HargaBeliStokAwal, IDPengguna uint, KodeProduk, NamaProduk string) (*models.Produk, error) {
	// Mulai transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("table-produk CreateProdukBaru begin tx: %w", err)
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// 1. Insert produk
	queryProduk := `INSERT INTO produk (kode, nama, id_kategori, id_satuan_dasar, harga_jual, stok, stok_minimum, aktif, dibuat_pada, diperbarui_pada)
            VALUES (?, ?, ?, ?, ?, ?, ?, 1, NOW(), NOW())`

	result, err := tx.ExecContext(ctx, queryProduk, KodeProduk, NamaProduk, IDKategori, IDSatuan, HargaJual, StokAwal, StokMinimum)
	if err != nil {
		return nil, fmt.Errorf("table-produk CreateProdukBaru insert produk: %w", err)
	}

	idProduk, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("table-produk CreateProdukBaru last insert id: %w", err)
	}

	// 2. Insert batch_stok dan mutasi_stok (hanya jika ada stok awal)
	if StokAwal > 0 {
		// Insert batch_stok
		queryBatch := `INSERT INTO batch_stok (
            id_produk, 
            id_item_pembelian, 
            tanggal_batch, 
            jumlah_awal, 
            jumlah_tersisa, 
            harga_beli_satuan, 
            id_satuan
        ) VALUES (?, NULL, NOW(), ?, ?, ?, ?)`

		_, err = tx.ExecContext(ctx, queryBatch,
			idProduk,
			StokAwal,
			StokAwal,
			HargaBeliStokAwal,
			IDSatuan,
		)

		if err != nil {
			return nil, fmt.Errorf("table-produk CreateProdukBaru insert batch_stok: %w", err)
		}

		// Insert mutasi_stok
		queryMutasi := `INSERT INTO mutasi_stok (
            id_produk,
            id_satuan,
            jumlah,
            jumlah_dasar,
            tipe_mutasi,
            referensi_id,
            referensi_tipe,
            keterangan,
            id_pengguna,
            dibuat_pada
        ) VALUES (?, ?, ?, ?, 'MASUK', NULL, 'STOK_AWAL', 'Stok awal produk', ?, NOW())`

		_, err = tx.ExecContext(ctx, queryMutasi,
			idProduk,
			IDSatuan,
			StokAwal,
			StokAwal,
			IDPengguna,
		)

		if err != nil {
			return nil, fmt.Errorf("table-produk CreateProdukBaru insert mutasi_stok: %w", err)
		}
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("table-produk CreateProdukBaru commit tx: %w", err)
	}

	return r.FindByID(ctx, uint(idProduk))
}
