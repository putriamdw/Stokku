package service

import (
	"testing"

	"stokku/app/model"
)

func TestHitungHargaJual(t *testing.T) {
	cases := []struct {
		harga  int64
		persen int
		want   int64
	}{
		{2500, 20, 3000},
		{1000, 0, 1000},
		{105, 10, 115},
		{999, 15, 1148},
	}
	for _, tc := range cases {
		if got := HitungHargaJual(tc.harga, tc.persen); got != tc.want {
			t.Errorf("harga=%d persen=%d: harap %d, dapat %d", tc.harga, tc.persen, tc.want, got)
		}
	}
}

func TestCekStok(t *testing.T) {
	if err := CekStok(10, 10); err != nil {
		t.Errorf("tepat sama dengan saldo seharusnya lolos, dapat %v", err)
	}
	if err := CekStok(10, 11); err == nil {
		t.Error("melebihi saldo seharusnya ditolak")
	}
	if err := CekStok(0, 1); err == nil {
		t.Error("saldo 0 seharusnya ditolak")
	}
}

func TestValidatePenjualan(t *testing.T) {
	if errs := ValidatePenjualan(model.PenjualanRequest{UserID: 1}); len(errs) != 0 {
		t.Errorf("tanpa items seharusnya lolos, dapat %v", errs)
	}
	if errs := ValidatePenjualan(model.PenjualanRequest{}); errs["user_id"] == "" {
		t.Error("user_id kosong seharusnya ditolak")
	}
	dup := model.PenjualanRequest{UserID: 1,
		Items: []model.ItemJual{{BarangID: 1, Jumlah: 1}, {BarangID: 1, Jumlah: 2}}}
	if errs := ValidatePenjualan(dup); len(errs) == 0 {
		t.Error("barang duplikat seharusnya ditolak")
	}
}
