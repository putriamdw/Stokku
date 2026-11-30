package model

import "time"

// Penerimaan adalah header penerimaan barang atas satu pengadaan
type Penerimaan struct {
	ID          int       `json:"id"`
	PengadaanID int       `json:"pengadaan_id"`
	UserID      int       `json:"user_id"`
	Tanggal     time.Time `json:"tanggal"`
}

// DetailPenerimaan adalah satu baris barang yang diterima
type DetailPenerimaan struct {
	ID           int    `json:"id"`
	PenerimaanID int    `json:"penerimaan_id"`
	BarangID     int    `json:"barang_id"`
	KodeBarang   string `json:"kode_barang"`
	NamaBarang   string `json:"nama_barang"`
	JumlahTerima int    `json:"jumlah_terima"`
	Harga        int64  `json:"harga"`
}

// PenerimaanLengkap = header + status pengadaan terkini + detail
type PenerimaanLengkap struct {
	Penerimaan
	StatusPengadaan string             `json:"status_pengadaan"`
	Items           []DetailPenerimaan `json:"items"`
}

// ItemTerima adalah satu item pada request penerimaan
type ItemTerima struct {
	BarangID     int `json:"barang_id"`
	JumlahTerima int `json:"jumlah_terima"`
}

// Body POST /penerimaan
// user_id dikirim manual selama belum ada login
type PenerimaanRequest struct {
	PengadaanID int          `json:"pengadaan_id"`
	UserID      int          `json:"user_id"`
	Items       []ItemTerima `json:"items"`
}