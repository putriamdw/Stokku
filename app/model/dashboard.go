package model

// AktivitasStok adalah mutasi kartu stok beserta nama barangnya
type AktivitasStok struct {
	MutasiStok
	KodeBarang string `json:"kode_barang"`
	NamaBarang string `json:"nama_barang"`
}

// Dashboard berisi statistik ringkas dan 5 aktivitas kartu stok terakhir
type Dashboard struct {
	JumlahBarang          int             `json:"jumlah_barang"`
	JumlahVendor          int             `json:"jumlah_vendor"`
	PengadaanDiproses     int             `json:"pengadaan_diproses"`
	PenjualanFinalHariIni int             `json:"penjualan_final_hari_ini"`
	AktivitasTerakhir     []AktivitasStok `json:"aktivitas_terakhir"`
}
