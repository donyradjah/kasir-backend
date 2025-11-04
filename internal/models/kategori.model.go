package models

import (
	"time"

	"github.com/donyradjah/kasir-backend/pkg/sqltype"
)

type Kategori struct {
	ID             uint      `json:"id"`
	Nama           string    `json:"nama"`
	Deskripsi      string    `json:"deskripsi"`
	DibuatPada     time.Time `json:"dibuat_pada"`
	DiperbaruiPada time.Time `json:"diperbarui_pada"`
}

type KategoriSql struct {
	ID             sqltype.NullInt64  `json:"id"`
	Nama           sqltype.NullString `json:"nama"`
	Deskripsi      sqltype.NullString `json:"deskripsi"`
	DibuatPada     sqltype.NullTime   `json:"dibuat_pada"`
	DiperbaruiPada sqltype.NullTime   `json:"diperbarui_pada"`
}

func (k *KategoriSql) ToKategori() Kategori {
	return Kategori{
		ID:             uint(k.ID.Int64),
		Nama:           k.Nama.String,
		Deskripsi:      k.Deskripsi.String,
		DibuatPada:     k.DibuatPada.Time,
		DiperbaruiPada: k.DiperbaruiPada.Time,
	}
}
