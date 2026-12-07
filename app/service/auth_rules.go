package service

import (
	"regexp"
	"strings"
	"unicode"

	"stokku/app/model"
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._]{3,50}$`)

var commonPasswords = map[string]bool{
	"password":    true,
	"password1":   true,
	"password123": true,
	"12345678":    true,
	"123456789":   true,
	"qwerty123":   true,
	"admin123":    true,
	"admin1234":   true,
	"letmein123":  true,
	"iloveyou1":   true,
	"welcome123":  true,
	"stokku123":   true,
	"qwertyuiop":  true,
}

// ValidateLogin memeriksa body login. Kekuatan password tidak diperiksa di sini.
func ValidateLogin(req model.LoginRequest) map[string]string {
	errs := map[string]string{}
	if strings.TrimSpace(req.Username) == "" {
		errs["username"] = "wajib diisi"
	}
	if req.Password == "" {
		errs["password"] = "wajib diisi"
	}
	return errs
}

// CheckPasswordStrength mengembalikan pesan kesalahan pertama, atau "" bila kuat.
func CheckPasswordStrength(password string) string {
	if len(password) < 8 {
		return "minimal 8 karakter"
	}
	if len(password) > 72 {
		return "maksimal 72 karakter"
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return "harus memuat huruf dan angka"
	}
	if commonPasswords[strings.ToLower(password)] {
		return "password terlalu umum"
	}
	return ""
}

// ValidateUsername mengembalikan pesan kesalahan atau "" bila valid.
func ValidateUsername(username string) string {
	if !usernamePattern.MatchString(username) {
		return "3-50 karakter, hanya huruf, angka, titik, dan garis bawah"
	}
	return ""
}
