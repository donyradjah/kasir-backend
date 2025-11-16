package satuan_request

// GetAllSatuanRequest - Request untuk mendapatkan semua satuan
type GetAllSatuanRequest struct {
	Limit int `json:"limit" validate:"omitempty,min=1,max=100"`
	Page  int `json:"page" validate:"omitempty,min=1"`
}

// GetByIDSatuanRequest - Request untuk mendapatkan satuan berdasarkan ID
type GetByIDSatuanRequest struct {
	ID uint `json:"id" validate:"required,min=1"`
}

// CreateSatuanRequest - Request untuk membuat satuan baru
type CreateSatuanRequest struct {
	Nama      string `json:"nama" validate:"required,min=3,max=100"`
	Singkatan string `json:"singkatan" validate:"required,min=1,max=10"`
}

// DeleteSatuanRequest - Request untuk menghapus satuan
type DeleteSatuanRequest struct {
	ID uint `json:"id" validate:"required,min=1"`
}

// UpdateSatuanRequest - Request untuk update satuan
type UpdateSatuanRequest struct {
	ID        uint   `json:"id" validate:"required,min=1"`
	Nama      string `json:"nama" validate:"required,min=3,max=100"`
	Singkatan string `json:"singkatan" validate:"required,min=1,max=10"`
}
