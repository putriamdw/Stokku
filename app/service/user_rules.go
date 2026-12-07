package service

import (
	"regexp"
	"strings"

	"stokku/app/model"
)

var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// ValidateEmail mengembalikan pesan kesalahan atau "" bila valid.
func ValidateEmail(email string) string {
	if len(email) > 100 || !emailPattern.MatchString(email) {
		return "format email tidak valid"
	}
	return ""
}

// ValidateCreateUser memeriksa body POST /users.
func ValidateCreateUser(req model.CreateUserRequest) map[string]string {
	errs := map[string]string{}
	if msg := ValidateUsername(req.Username); msg != "" {
		errs["username"] = msg
	}
	if msg := ValidateEmail(req.Email); msg != "" {
		errs["email"] = msg
	}
	if msg := CheckPasswordStrength(req.Password); msg != "" {
		errs["password"] = msg
	}
	if strings.TrimSpace(req.Role) == "" {
		errs["role"] = "wajib diisi"
	}
	return errs
}

// ValidateReplaceUser memeriksa body PUT /users/:id.
// Password opsional; bila diisi harus kuat.
func ValidateReplaceUser(req model.ReplaceUserRequest) map[string]string {
	errs := map[string]string{}
	if msg := ValidateUsername(req.Username); msg != "" {
		errs["username"] = msg
	}
	if msg := ValidateEmail(req.Email); msg != "" {
		errs["email"] = msg
	}
	if req.Password != nil && *req.Password != "" {
		if msg := CheckPasswordStrength(*req.Password); msg != "" {
			errs["password"] = msg
		}
	}
	return errs
}

// ValidatePatchUser memeriksa body PATCH /users/:id.
func ValidatePatchUser(req model.PatchUserRequest) map[string]string {
	errs := map[string]string{}
	if req.Username != nil {
		if msg := ValidateUsername(*req.Username); msg != "" {
			errs["username"] = msg
		}
	}
	if req.Email != nil {
		if msg := ValidateEmail(*req.Email); msg != "" {
			errs["email"] = msg
		}
	}
	if req.Password != nil && *req.Password != "" {
		if msg := CheckPasswordStrength(*req.Password); msg != "" {
			errs["password"] = msg
		}
	}
	return errs
}

// ApplyPatchUser menyalin field yang tidak nil ke user lama.
func ApplyPatchUser(user model.User, req model.PatchUserRequest) model.User {
	if req.Username != nil {
		user.Username = *req.Username
	}
	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}
	return user
}

// IsEmptyPatchUser bernilai true bila tidak ada field yang dikirim.
func IsEmptyPatchUser(req model.PatchUserRequest) bool {
	return req.Username == nil && req.Email == nil && req.Password == nil && req.IsActive == nil
}
