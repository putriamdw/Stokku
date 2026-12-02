package model

import "time"

// StokBarang adalah ringkasan stok satu barang (dari view v_stok_barang)
type StokBarang struct {
	BarangID   int    `json:"barang_id"`
	Kode       string `json:"kode"`
	Nama       string `json:"nama"`
	NamaSatuan string `json:"nama_satuan"`
	Harga      int64  `json:"harga"`
	Stok       int    `json:"stok"`
}

// MutasiStok adalah satu baris kartu stok
type MutasiStok struct {
	ID        int       `json:"id"`
	BarangID  int       `json:"barang_id"`
	Jenis     string    `json:"jenis"`
	Jumlah    int       `json:"jumlah"`
	Saldo     int       `json:"saldo"`
	RefTipe   string    `json:"ref_tipe"`
	RefID     int       `json:"ref_id"`
	CreatedAt time.Time `json:"created_at"`
}

// KartuStokBarang = ringkasan barang + riwayat mutasinya
type KartuStokBarang struct {
	StokBarang
	Riwayat []MutasiStok `json:"riwayat"`
}
