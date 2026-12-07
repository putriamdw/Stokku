package service

import (
	"strings"

	"stokku/app/model"
	"stokku/helper"
)

// CanAccessUser: pemilik data selalu boleh; selain itu butuh permission :any.
// Fail closed bila permission set nil.
func CanAccessUser(current model.AuthUser, targetID int, perms helper.PermissionSet, anyPermission string) bool {
	if perms == nil {
		return false
	}
	if current.UserID == targetID && current.UserID > 0 {
		return true
	}
	return perms.Can(current.Role, anyPermission)
}

// ValidateAssignRole memeriksa body PATCH /users/:id/role.
func ValidateAssignRole(current model.AuthUser, targetID int, req model.AssignRoleRequest) map[string]string {
	errs := map[string]string{}
	if strings.TrimSpace(req.Role) == "" {
		errs["role"] = "wajib diisi"
	}
	if targetID == current.UserID {
		errs["role"] = "tidak boleh mengubah role diri sendiri"
	}
	return errs
}

// CanDeleteUser: tidak boleh menghapus akun sendiri.
func CanDeleteUser(current model.AuthUser, targetID int) bool {
	return targetID > 0 && targetID != current.UserID
}
