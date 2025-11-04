package models

import (
	"time"

	"github.com/donyradjah/kasir-backend/pkg/sqltype"
)

type Satuan struct {
	ID         uint      `json:"id"`
	Nama       string    `json:"nama"`
	Singkatan  string    `json:"singkatan"`
	DibuatPada time.Time `json:"dibuat_pada"`
}

type SatuanSql struct {
	ID         sqltype.NullInt64  `json:"id"`
	Nama       sqltype.NullString `json:"nama"`
	Singkatan  sqltype.NullString `json:"singkatan"`
	DibuatPada sqltype.NullTime   `json:"dibuat_pada"`
}

func (s *SatuanSql) ToSatuan() Satuan {
	return Satuan{
		ID:         uint(s.ID.Int64),
		Nama:       s.Nama.String,
		Singkatan:  s.Singkatan.String,
		DibuatPada: s.DibuatPada.Time,
	}
}
