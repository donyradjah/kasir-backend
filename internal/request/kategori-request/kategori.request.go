package kategori_request

// GetAllKategoriRequest - Request untuk mendapatkan semua kategori
type GetAllKategoriRequest struct {
	Limit int `json:"limit" validate:"omitempty,min=1,max=100"`
	Page  int `json:"page" validate:"omitempty,min=1"`
}

// GetByIDKategoriRequest - Request untuk mendapatkan kategori berdasarkan ID
type GetByIDKategoriRequest struct {
	ID uint `json:"id" validate:"required,min=1"`
}

// CreateKategoriRequest - Request untuk membuat kategori baru
type CreateKategoriRequest struct {
	Nama      string `json:"nama" validate:"required,min=3,max=100"`
	Deskripsi string `json:"deskripsi" validate:"omitempty,max=255"`
}

// DeleteKategoriRequest - Request untuk menghapus kategori
type DeleteKategoriRequest struct {
	ID uint `json:"id" validate:"required,min=1"`
}

// UpdateKategoriRequest - Request untuk update kategori
type UpdateKategoriRequest struct {
	ID        uint   `json:"id" validate:"required,min=1"`
	Nama      string `json:"nama" validate:"required,min=3,max=100"`
	Deskripsi string `json:"deskripsi" validate:"omitempty,max=255"`
}
