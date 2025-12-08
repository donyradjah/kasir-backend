package models

import (
	"time"

	"github.com/donyradjah/kasir-backend/pkg/sqltype"
)

type Produk struct {
	ID             uint      `json:"id"`
	Kode           string    `json:"kode"`
	Nama           string    `json:"nama"`
	IDKategori     uint      `json:"id_kategori"`
	IDSatuanDasar  uint      `json:"id_satuan_dasar"`
	HargaJual      uint      `json:"harga_jual"`
	Stok           uint      `json:"stok"`
	StokMinimum    uint      `json:"stok_minimum"`
	Aktif          int       `json:"aktif"`
	DibuatPada     time.Time `json:"dibuat_pada"`
	DiperbaruiPada time.Time `json:"diperbarui_pada"`

	Kategori    *Kategori `json:"kategori,omitempty"`
	SatuanDasar *Satuan   `json:"satuan_dasar,omitempty"`
}

type ProdukSql struct {
	ID             sqltype.NullInt64  `json:"id"`
	Kode           sqltype.NullString `json:"kode"`
	Nama           sqltype.NullString `json:"nama"`
	IDKategori     sqltype.NullInt64  `json:"id_kategori"`
	IDSatuanDasar  sqltype.NullInt64  `json:"id_satuan_dasar"`
	HargaJual      sqltype.NullInt64  `json:"harga_jual"`
	Stok           sqltype.NullInt64  `json:"stok"`
	StokMinimum    sqltype.NullInt64  `json:"stok_minimum"`
	Aktif          sqltype.NullInt64  `json:"aktif"`
	DibuatPada     sqltype.NullTime   `json:"dibuat_pada"`
	DiperbaruiPada sqltype.NullTime   `json:"diperbarui_pada"`
}

func (p *ProdukSql) ToProduk() Produk {
	return Produk{
		ID:             uint(p.ID.Int64),
		Kode:           p.Kode.String,
		Nama:           p.Nama.String,
		IDKategori:     uint(p.IDKategori.Int64),
		IDSatuanDasar:  uint(p.IDSatuanDasar.Int64),
		HargaJual:      uint(p.HargaJual.Int64),
		Stok:           uint(p.Stok.Int64),
		StokMinimum:    uint(p.StokMinimum.Int64),
		Aktif:          int(p.Aktif.Int64),
		DibuatPada:     p.DibuatPada.Time,
		DiperbaruiPada: p.DiperbaruiPada.Time,
	}
}
