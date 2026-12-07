package service

import (
	"testing"

	"stokku/app/model"
	"stokku/helper"
)

func TestCanAccessUser(t *testing.T) {
	perms := helper.NewPermissionSet(map[string][]string{
		"admin":  {"user:read:any", "user:update:any", "penjualan:update:any"},
		"kasir":  {"penjualan:write"},
		"gudang": {},
	})
	current := model.AuthUser{UserID: 3, Username: "kasir1", Role: "kasir"}
	cases := []struct {
		name   string
		user   model.AuthUser
		target int
		perms  helper.PermissionSet
		perm   string
		want   bool
	}{
		{"pemilik", current, 3, perms, "user:read:any", true},
		{"bukan pemilik tanpa permission", current, 4, perms, "user:read:any", false},
		{"bukan pemilik dengan permission", model.AuthUser{UserID: 1, Role: "admin"}, 4, perms, "user:read:any", true},
		{"perms nil ditolak", model.AuthUser{UserID: 3, Role: "kasir"}, 3, nil, "user:read:any", false},
		{"role tak dikenal", model.AuthUser{UserID: 9, Role: "hantu"}, 4, perms, "user:read:any", false},
	}
	for _, tc := range cases {
		if got := CanAccessUser(tc.user, tc.target, tc.perms, tc.perm); got != tc.want {
			t.Errorf("%s: want %v, dapat %v", tc.name, tc.want, got)
		}
	}
}

func TestValidateAssignRole(t *testing.T) {
	current := model.AuthUser{UserID: 1, Role: "admin"}
	if errs := ValidateAssignRole(current, 2, model.AssignRoleRequest{Role: "kasir"}); len(errs) != 0 {
		t.Errorf("valid seharusnya lolos, dapat %v", errs)
	}
	if errs := ValidateAssignRole(current, 2, model.AssignRoleRequest{}); errs["role"] == "" {
		t.Error("role kosong seharusnya ditolak")
	}
	if errs := ValidateAssignRole(current, 1, model.AssignRoleRequest{Role: "kasir"}); errs["role"] == "" {
		t.Error("ubah role diri sendiri seharusnya ditolak")
	}
}

func TestCanDeleteUser(t *testing.T) {
	current := model.AuthUser{UserID: 5}
	if CanDeleteUser(current, 5) {
		t.Error("hapus diri sendiri harus ditolak")
	}
	if !CanDeleteUser(current, 6) {
		t.Error("hapus user lain harus boleh (permission dicek middleware)")
	}
	if CanDeleteUser(current, 0) {
		t.Error("target id tidak valid harus ditolak")
	}
}
