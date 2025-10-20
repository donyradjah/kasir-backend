package pengguna_request

// GetAllPenggunaRequest - Request untuk mendapatkan semua pengguna
type GetAllPenggunaRequest struct {
	Limit int `json:"limit" validate:"omitempty,min=1,max=100"`
	Page  int `json:"page" validate:"omitempty,min=1"`
}

// GetByIDPenggunaRequest - Request untuk mendapatkan pengguna berdasarkan ID
type GetByIDPenggunaRequest struct {
	ID uint `json:"id" validate:"required,min=1"`
}

// CreatePenggunaRequest - Request untuk membuat pengguna baru
type CreatePenggunaRequest struct {
	NamaPengguna string `json:"nama_pengguna" validate:"required,min=3,max=50,username_format"`
	KataSandi    string `json:"kata_sandi" validate:"required,min=8,strong_password"`
	NamaLengkap  string `json:"nama_lengkap" validate:"required,min=3,max=100"`
	Peran        string `json:"peran" validate:"required,oneof=admin kasir manajer"`
}

// DeletePenggunaRequest - Request untuk menghapus pengguna
type DeletePenggunaRequest struct {
	ID uint `json:"id" validate:"required,min=1"`
}

// UpdatePenggunaRequest - Request untuk update pengguna
type UpdatePenggunaRequest struct {
	ID           uint   `json:"id" validate:"required,min=1"`
	NamaPengguna string `json:"nama_pengguna" validate:"required,min=3,max=50,username_format"`
	NamaLengkap  string `json:"nama_lengkap" validate:"omitempty,min=3,max=100"`
	Peran        string `json:"peran" validate:"omitempty,oneof=admin kasir manajer"`
}

// UpdateProfileRequest - Request untuk update profil sendiri
type UpdateProfileRequest struct {
	ID           uint   `json:"id" validate:"required,min=1"`
	NamaPengguna string `json:"nama_pengguna" validate:"required,min=3,max=50,username_format"`
	NamaLengkap  string `json:"nama_lengkap" validate:"required,min=3,max=100"`
}

// ChangePasswordRequest - Request untuk ubah password
type ChangePasswordRequest struct {
	ID            uint   `json:"id" validate:"required,min=1"`
	KataSandiLama string `json:"kata_sandi_lama" validate:"required,min=6"`
	KataSandiBaru string `json:"kata_sandi_baru" validate:"required,min=8,strong_password"`
}

// ChangeRoleRequest - Request untuk ubah role
type ChangeRoleRequest struct {
	ID    uint   `json:"id" validate:"required,min=1"`
	Peran string `json:"peran" validate:"required,oneof=admin kasir manajer"`
}

// ResetPasswordRequest - Request untuk reset password
type ResetPasswordRequest struct {
	ID            uint   `json:"id" validate:"required,min=1"`
	KataSandiBaru string `json:"kata_sandi_baru" validate:"required,min=8,strong_password"`
}
