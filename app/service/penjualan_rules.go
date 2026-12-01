package service

import (
	"fmt"

	"stokku/app/model"
)

// ValidatePenjualan memeriksa body POST /penjualan
func ValidatePenjualan(req model.PenjualanRequest) map[string]string {
	errs := map[string]string{}
	if req.UserID < 1 {
		errs["user_id"] = "wajib diisi (kasir)"
	}
	if req.MarginID != nil && *req.MarginID < 1 {
		errs["margin_id"] = "tidak valid"
	}
	if len(req.Items) > 100 {
		errs["items"] = "maksimal 100 barang"
		return errs
	}
	seen := map[int]bool{}
	for i, it := range req.Items {
		if it.BarangID < 1 {
			errs[fmt.Sprintf("items[%d].barang_id", i)] = "wajib diisi"
		} else if seen[it.BarangID] {
			errs[fmt.Sprintf("items[%d].barang_id", i)] = "barang tidak boleh duplikat"
		}
		seen[it.BarangID] = true
		if it.Jumlah < 1 {
			errs[fmt.Sprintf("items[%d].jumlah", i)] = "harus lebih dari 0"
		} else if it.Jumlah > maxJumlahItem {
			errs[fmt.Sprintf("items[%d].jumlah", i)] = "terlalu besar"
		}
	}
	return errs
}

// ValidateDetailPenjualan memeriksa body POST /penjualan/:id/detail
func ValidateDetailPenjualan(req model.DetailPenjualanRequest) map[string]string {
	errs := map[string]string{}
	if req.BarangID < 1 {
		errs["barang_id"] = "wajib diisi"
	}
	if req.Jumlah < 1 {
		errs["jumlah"] = "harus lebih dari 0"
	} else if req.Jumlah > maxJumlahItem {
		errs["jumlah"] = "terlalu besar"
	}
	return errs
}

// HitungHargaJual = harga + harga x persen / 100 (bilangan bulat, dibulatkan ke bawah)
func HitungHargaJual(harga int64, persen int) int64 {
	return harga + harga*int64(persen)/100
}

// CekStok memastikan jumlah yang dijual tidak melebihi saldo kartu stok
func CekStok(saldo, jumlah int) error {
	if jumlah > saldo {
		return &model.RuleError{Message: fmt.Sprintf("stok tidak cukup (sisa %d)", saldo)}
	}
	return nil
}

// IsValidStatusPenjualan memeriksa nilai filter ?status= pada list penjualan
func IsValidStatusPenjualan(status string) bool {
	return status == "draft" || status == "final"
}
