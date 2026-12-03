package model

// Role adalah peran pengguna. Nama role selalu huruf kecil.
type Role struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// CreateRoleRequest adalah body POST /roles
type CreateRoleRequest struct {
	Name string `json:"name"`
}

// ReplaceRoleRequest adalah body PUT /roles/:id
type ReplaceRoleRequest struct {
	Name string `json:"name"`
}
