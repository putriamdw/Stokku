package service

type Services struct {
	Satuan     *SatuanService
	Barang     *BarangService
	Vendor     *VendorService
	Margin     *MarginService
	Pengadaan  *PengadaanService
	Penerimaan *PenerimaanService
	Penjualan  *PenjualanService
	KartuStok  *KartuStokService
	Dashboard  *DashboardService
}
