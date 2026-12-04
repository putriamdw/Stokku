package helper

// PermissionSet memetakan nama role ke daftar permission.
// Dibaca sekali saat aplikasi start (lihat RBAC_SPEC.md §8).
type PermissionSet map[string][]string

// NewPermissionSet membungkus hasil LoadPermissions.
func NewPermissionSet(perms map[string][]string) PermissionSet {
	return PermissionSet(perms)
}

// Can fail closed: receiver nil, role tak dikenal, atau permission tak dikenal
// selalu menghasilkan false.
func (p PermissionSet) Can(role, permission string) bool {
	if p == nil {
		return false
	}
	for _, name := range p[role] {
		if name == permission {
			return true
		}
	}
	return false
}

// PermissionsOf mengembalikan daftar permission milik role (boleh kosong).
func (p PermissionSet) PermissionsOf(role string) []string {
	if p == nil {
		return []string{}
	}
	perms := make([]string, len(p[role]))
	copy(perms, p[role])
	return perms
}

// KnownRoles mengembalikan semua nama role yang dimuat dari database.
func (p PermissionSet) KnownRoles() []string {
	roles := make([]string, 0, len(p))
	for role := range p {
		roles = append(roles, role)
	}
	return roles
}

// IsKnownRole bernilai true untuk role yang ada di database, termasuk role
// tanpa permission (muncul karena LEFT JOIN).
func (p PermissionSet) IsKnownRole(role string) bool {
	if p == nil {
		return false
	}
	_, ok := p[role]
	return ok
}
