package model

import "time"

// Penjualan adalah header penjualan. Status: draft atau final
type Penjualan struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	NamaKasir string    `json:"nama_kasir"`
	MarginID  int       `json:"margin_id"`
	Persen    int       `json:"persen"`
	Tanggal   time.Time `json:"tanggal"`
	Status    string    `json:"status"`
	Total     int64     `json:"total"`
}

// DetailPenjualan adalah satu baris barang pada penjualan
type DetailPenjualan struct {
	ID          int    `json:"id"`
	PenjualanID int    `json:"penjualan_id"`
	BarangID    int    `json:"barang_id"`
	KodeBarang  string `json:"kode_barang"`
	NamaBarang  string `json:"nama_barang"`
	Jumlah      int    `json:"jumlah"`
	HargaJual   int64  `json:"harga_jual"`
	Subtotal    int64  `json:"subtotal"`
}

// PenjualanLengkap = header + detail
type PenjualanLengkap struct {
	Penjualan
	Items []DetailPenjualan `json:"items"`
}

// ItemJual adalah satu item keranjang
type ItemJual struct {
	BarangID int `json:"barang_id"`
	Jumlah   int `json:"jumlah"`
}

// PenjualanRequest adalah body POST /penjualan
// margin_id kosong berarti memakai margin aktif. items opsional (keranjang sekaligus)
type PenjualanRequest struct {
	UserID   int        `json:"user_id"`
	MarginID *int       `json:"margin_id"`
	Items    []ItemJual `json:"items"`
}

// DetailPenjualanRequest adalah body POST /penjualan/:id/detail
type DetailPenjualanRequest struct {
	BarangID int `json:"barang_id"`
	Jumlah   int `json:"jumlah"`
}
