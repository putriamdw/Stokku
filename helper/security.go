package helper

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

// dummyHash dipakai agar login dengan username tidak dikenal tetap menjalankan
// bcrypt (mencegah timing attack / user enumeration).
var dummyHash = func() []byte {
	h, err := bcrypt.GenerateFromPassword([]byte("stokku-dummy-password"), bcryptCost)
	if err != nil {
		panic("gagal membuat dummy hash: " + err.Error())
	}
	return h
}()

// HashPassword menghasilkan hash bcrypt cost 12.
func HashPassword(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(h), nil
}

// VerifyPassword membandingkan password dengan hash bcrypt.
func VerifyPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// VerifyDummyPassword melakukan verifikasi terhadap hash palsu.
// Hasilnya sengaja diabaikan; tujuannya menyamakan waktu respons.
func VerifyDummyPassword(password string) {
	_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
}

// RandomToken membuat token acak kriptografis lalu mengembalikannya sebagai hex.
func RandomToken(nBytes int) (string, error) {
	buf := make([]byte, nBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// SHA256Hex mengembalikan hash SHA-256 dalam bentuk hex 64 karakter.
func SHA256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
