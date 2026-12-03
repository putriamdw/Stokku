package model

import "time"

// User adalah akun pengguna. Password (hash) tidak pernah ikut ke JSON.
type User struct {
	ID        int       `json:"id"`
	RoleID    int       `json:"role_id"`
	Role      string    `json:"role"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	Password  string    `json:"-"`
}

// CreateUserRequest adalah body POST /users. Role diisi nama role, mis. "kasir".
type CreateUserRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

// ReplaceUserRequest adalah body PUT /users/:id.
// Field kosong (nil) berarti nilai lama dipertahankan.
type ReplaceUserRequest struct {
	Username string  `json:"username"`
	Email    string  `json:"email"`
	Password *string `json:"password"`
	IsActive *bool   `json:"is_active"`
}

// PatchUserRequest adalah body PATCH /users/:id. Nil berarti tidak diubah.
type PatchUserRequest struct {
	Username *string `json:"username"`
	Email    *string `json:"email"`
	Password *string `json:"password"`
	IsActive *bool   `json:"is_active"`
}

// AssignRoleRequest adalah body PATCH /users/:id/role
type AssignRoleRequest struct {
	Role string `json:"role"`
}
