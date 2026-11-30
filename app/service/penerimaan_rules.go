package service

import (
	"fmt"

	"stokku/app/model"
)

func ValidatePenerimaan(req model.PenerimaanRequest) map[string]string {
	errs := map[string]string{}
	if req.PengadaanID < 1 {
		errs["pengadaan_id"] = "wajib diisi"
	}
	if req.UserID < 1 {
		errs["user_id"] = "wajib diisi"
	}
	if len(req.Items) == 0 {
		errs["items"] = "minimal satu barang"
		return errs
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
		if it.JumlahTerima < 1 {
			errs[fmt.Sprintf("items[%d].jumlah_terima", i)] = "harus lebih dari 0"
		} else if it.JumlahTerima > maxJumlahItem {
			errs[fmt.Sprintf("items[%d].jumlah_terima", i)] = "terlalu besar"
		}
	}
	return errs
}

func CekPenerimaan(status string, sisa map[int]int, items []model.ItemTerima) error {
	if status == "selesai" {
		return &model.RuleError{Message: "pengadaan sudah selesai"}
	}
	for _, it := range items {
		s, ada := sisa[it.BarangID]
		if !ada {
			return &model.RuleError{Message: fmt.Sprintf("barang id %d tidak ada pada pengadaan ini", it.BarangID)}
		}
		if it.JumlahTerima > s {
			return &model.RuleError{Message: fmt.Sprintf(
				"jumlah terima barang id %d melebihi sisa (sisa %d)", it.BarangID, s)}
		}
	}
	return nil
}