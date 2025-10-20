package models

import (
	"time"

	"github.com/donyradjah/kasir-backend/pkg/sqltype"
)

// Pengguna - Model untuk API response (clean, no NULL types)
type Pengguna struct {
	ID             uint      `json:"id"`
	NamaPengguna   string    `json:"nama_pengguna"`
	KataSandi      string    `json:"-"` // Hidden from JSON
	NamaLengkap    string    `json:"nama_lengkap"`
	Peran          string    `json:"peran"`
	DibuatPada     time.Time `json:"dibuat_pada"`
	DiperbaruiPada time.Time `json:"diperbarui_pada"`
}

// PenggunaSql - Model untuk scan dari database (dengan NULL types)
type PenggunaSql struct {
	ID             sqltype.NullInt64  `json:"id"`
	NamaPengguna   sqltype.NullString `json:"nama_pengguna"`
	KataSandi      sqltype.NullString `json:"-"`
	NamaLengkap    sqltype.NullString `json:"nama_lengkap"`
	Peran          sqltype.NullString `json:"peran"`
	DibuatPada     sqltype.NullTime   `json:"dibuat_pada"`
	DiperbaruiPada sqltype.NullTime   `json:"diperbarui_pada"`
}

// ToPengguna - Convert dari SQL model ke API model
func (p *PenggunaSql) ToPengguna() Pengguna {
	return Pengguna{
		ID:             uint(p.ID.Int64),
		NamaPengguna:   p.NamaPengguna.String,
		KataSandi:      p.KataSandi.String,
		NamaLengkap:    p.NamaLengkap.String,
		Peran:          p.Peran.String,
		DibuatPada:     p.DibuatPada.Time,
		DiperbaruiPada: p.DiperbaruiPada.Time,
	}
}
