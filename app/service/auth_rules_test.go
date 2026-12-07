package service

import (
	"strings"
	"testing"

	"stokku/app/model"
)

func TestValidateLogin(t *testing.T) {
	if errs := ValidateLogin(model.LoginRequest{Username: "admin", Password: "x"}); len(errs) != 0 {
		t.Errorf("login valid seharusnya lolos, dapat %v", errs)
	}
	errs := ValidateLogin(model.LoginRequest{})
	if errs["username"] == "" || errs["password"] == "" {
		t.Errorf("username/password kosong harus ditolak, dapat %v", errs)
	}
	if errs := ValidateLogin(model.LoginRequest{Username: "   ", Password: ""}); len(errs) != 2 {
		t.Errorf("username spasi harus ditolak, dapat %v", errs)
	}
}

func TestCheckPasswordStrength(t *testing.T) {
	cases := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"valid", "Rahasia123", false},
		{"terlalu pendek", "Ra1", true},
		{"tanpa angka", "RahasiaPanjang", true},
		{"tanpa huruf", "1234567890", true},
		{"password umum", "password1", true},
		{"password umum beda huruf", "PASSWORD1", true},
		{"terlalu panjang", strings.Repeat("a1", 37), true},
	}
	for _, tc := range cases {
		if got := CheckPasswordStrength(tc.password) != ""; got != tc.wantErr {
			t.Errorf("%s: wantErr=%v, dapat %q", tc.name, tc.wantErr, CheckPasswordStrength(tc.password))
		}
	}
}

func TestValidateUsername(t *testing.T) {
	cases := []struct {
		name     string
		username string
		ok       bool
	}{
		{"valid", "kasir_1.utama", true},
		{"minimal tiga", "abc", true},
		{"terlalu pendek", "ab", false},
		{"spasi", "kasir 1", false},
		{"simbol", "kasir#1", false},
		{"terlalu panjang", strings.Repeat("a", 51), false},
	}
	for _, tc := range cases {
		if got := ValidateUsername(tc.username) == ""; got != tc.ok {
			t.Errorf("%s: want ok=%v, dapat %v", tc.name, tc.ok, got)
		}
	}
}
