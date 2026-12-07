package service

import (
	"fmt"
	"regexp"
)

var roleNamePattern = regexp.MustCompile(`^[a-z0-9_]{3,20}$`)

// ValidateRoleName memeriksa nama role: huruf kecil, 3-20, huruf/angka/underscore.
func ValidateRoleName(name string) map[string]string {
	errs := map[string]string{}
	if !roleNamePattern.MatchString(name) {
		errs["name"] = "3-20 karakter, hanya huruf kecil, angka, dan garis bawah"
	}
	return errs
}

// CanDeleteRole mengembalikan keputusan dan alasannya bila role tidak boleh dihapus.
func CanDeleteRole(name string, usedByUsers int) (bool, string) {
	if name == "admin" {
		return false, "role admin tidak boleh dihapus"
	}
	if usedByUsers > 0 {
		return false, fmt.Sprintf("role masih dipakai oleh %d user", usedByUsers)
	}
	return true, ""
}

// CanModifyRole bernilai false untuk role admin (terkunci).
func CanModifyRole(name string) bool {
	return name != "admin"
}
