package service

import (
	"errors"
	"testing"

	"stokku/app/model"
)

func TestCekPenerimaan(t *testing.T) {
	sisa := map[int]int{1: 50, 2: 10}
	cases := []struct {
		name    string
		status  string
		items   []model.ItemTerima
		wantErr bool
	}{
		{"sebagian", "diproses", []model.ItemTerima{{BarangID: 1, JumlahTerima: 30}}, false},
		{"tepat sisa", "diproses", []model.ItemTerima{{BarangID: 1, JumlahTerima: 50}}, false},
		{"melebihi sisa", "diproses", []model.ItemTerima{{BarangID: 1, JumlahTerima: 51}}, true},
		{"barang tidak ada di PO", "diproses", []model.ItemTerima{{BarangID: 9, JumlahTerima: 1}}, true},
		{"pengadaan selesai", "selesai", []model.ItemTerima{{BarangID: 1, JumlahTerima: 1}}, true},
	}
	for _, tc := range cases {
		err := CekPenerimaan(tc.status, sisa, tc.items)
		if (err != nil) != tc.wantErr {
			t.Errorf("%s: wantErr=%v, dapat %v", tc.name, tc.wantErr, err)
		}
		var re *model.RuleError
		if err != nil && !errors.As(err, &re) {
			t.Errorf("%s: error seharusnya *model.RuleError", tc.name)
		}
	}
}

func TestValidatePenerimaan(t *testing.T) {
	ok := model.PenerimaanRequest{PengadaanID: 1, UserID: 1,
		Items: []model.ItemTerima{{BarangID: 1, JumlahTerima: 5}}}
	if errs := ValidatePenerimaan(ok); len(errs) != 0 {
		t.Fatalf("seharusnya lolos, dapat %v", errs)
	}
	if errs := ValidatePenerimaan(model.PenerimaanRequest{PengadaanID: 1, UserID: 1}); errs["items"] == "" {
		t.Error("items kosong seharusnya ditolak")
	}
	dup := model.PenerimaanRequest{PengadaanID: 1, UserID: 1,
		Items: []model.ItemTerima{{BarangID: 1, JumlahTerima: 5}, {BarangID: 1, JumlahTerima: 2}}}
	if errs := ValidatePenerimaan(dup); len(errs) == 0 {
		t.Error("barang duplikat seharusnya ditolak")
	}
}