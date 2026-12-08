package service

type Services struct {
	Auth       *AuthService
	User       *UserService
	Role       *RoleService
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
