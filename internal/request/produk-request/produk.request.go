package produk_request

// GetAllProdukRequest - Request untuk mendapatkan semua produk
type GetAllProdukRequest struct {
	Limit int `json:"limit" validate:"omitempty,min=1,max=100"`
	Page  int `json:"page" validate:"omitempty,min=1"`
}

// CreateProdukBaruRequest - Request untuk membuat produk baru
type CreateProdukBaruRequest struct {
	KodeProduk        string `json:"kode_produk" validate:"required,min=1,max=50"`
	NamaProduk        string `json:"nama_produk" validate:"required,min=3,max=100"`
	IDKategori        uint   `json:"id_kategori" validate:"required,min=1"`
	IDSatuanDasar     uint   `json:"id_satuan_dasar" validate:"required,min=1"`
	StokAwal          uint   `json:"stok_awal" validate:"required,min=0"`
	StokMinimum       uint   `json:"stok_minimum" validate:"required,min=0"`
	HargaJual         uint   `json:"harga_jual" validate:"required,min=0"`
	HargaBeliStokAwal uint   `json:"harga_beli_stok_awal" validate:"required,min=0"`
}
