package service

import (
	"strings"
	"testing"
)

func TestValidateRoleName(t *testing.T) {
	cases := []struct {
		name string
		role string
		ok   bool
	}{
		{"valid", "auditor", true},
		{"dengan garis bawah", "auditor_1", true},
		{"huruf besar", "Auditor", false},
		{"terlalu pendek", "ab", false},
		{"terlalu panjang", strings.Repeat("a", 21), false},
		{"dengan tanda hubung", "auditor-1", false},
	}
	for _, tc := range cases {
		if got := len(ValidateRoleName(tc.role)) == 0; got != tc.ok {
			t.Errorf("%s: want ok=%v, dapat %v", tc.name, tc.ok, got)
		}
	}
}

func TestCanDeleteRole(t *testing.T) {
	cases := []struct {
		name    string
		role    string
		used    int
		allowed bool
	}{
		{"admin terkunci", "admin", 0, false},
		{"masih dipakai", "kasir", 2, false},
		{"bebas", "auditor", 0, true},
	}
	for _, tc := range cases {
		allowed, reason := CanDeleteRole(tc.role, tc.used)
		if allowed != tc.allowed {
			t.Errorf("%s: want allowed=%v, dapat %v", tc.name, tc.allowed, allowed)
		}
		if !allowed && reason == "" {
			t.Errorf("%s: alasan tidak boleh kosong", tc.name)
		}
	}
}

func TestCanModifyRole(t *testing.T) {
	if CanModifyRole("admin") {
		t.Error("role admin harus terkunci")
	}
	if !CanModifyRole("kasir") {
		t.Error("role kasir boleh diubah")
	}
}
