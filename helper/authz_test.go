package helper

import (
	"reflect"
	"testing"
)

func TestCanFailClosed(t *testing.T) {
	var nilSet PermissionSet
	if nilSet.Can("admin", "user:list") {
		t.Fatal("nil set harus false")
	}
	perms := NewPermissionSet(map[string][]string{
		"admin":   {"user:list", "user:create"},
		"auditor": {},
	})
	if perms.Can("tidakada", "user:list") {
		t.Fatal("role tak dikenal harus false")
	}
	if perms.Can("admin", "penjualan:write") {
		t.Fatal("permission tak dikenal harus false")
	}
	if !perms.Can("admin", "user:list") {
		t.Fatal("permission yang dimiliki harus true")
	}
	if perms.Can("auditor", "user:list") {
		t.Fatal("role tanpa permission harus false")
	}
}

func TestKnownRoles(t *testing.T) {
	perms := NewPermissionSet(map[string][]string{
		"admin":   {"user:list"},
		"auditor": {},
	})
	if !perms.IsKnownRole("auditor") {
		t.Fatal("role tanpa permission tetap harus dikenal")
	}
	if perms.IsKnownRole("hantu") {
		t.Fatal("role tak dikenal harus false")
	}
	var nilSet PermissionSet
	if nilSet.IsKnownRole("admin") {
		t.Fatal("nil set tidak mengenal role apa pun")
	}
}

func TestPermissionsOf(t *testing.T) {
	perms := NewPermissionSet(map[string][]string{"admin": {"a", "b"}})
	got := perms.PermissionsOf("admin")
	if !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("permissions salah: %v", got)
	}
	if len(perms.PermissionsOf("kasir")) != 0 {
		t.Fatal("role tanpa permission harus mengembalikan daftar kosong")
	}
	got[0] = "diubah"
	if perms.PermissionsOf("admin")[0] != "a" {
		t.Fatal("PermissionsOf harus mengembalikan salinan")
	}
}
