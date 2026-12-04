package helper

import (
	"regexp"
	"strings"
	"testing"
)

func TestHashPassword(t *testing.T) {
	hash, err := HashPassword("Rahasia123")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if hash == "Rahasia123" {
		t.Fatal("hash tidak boleh sama dengan plaintext")
	}
	if !strings.HasPrefix(hash, "$2a$12$") && !strings.HasPrefix(hash, "$2b$12$") {
		t.Fatalf("cost hash bukan 12: %s", hash[:7])
	}
	other, err := HashPassword("Rahasia123")
	if err != nil {
		t.Fatalf("hash kedua: %v", err)
	}
	if hash == other {
		t.Fatal("dua hash password yang sama harus berbeda karena salt")
	}
}

func TestVerifyPassword(t *testing.T) {
	hash, err := HashPassword("Rahasia123")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if !VerifyPassword(hash, "Rahasia123") {
		t.Fatal("password benar harus lolos")
	}
	if VerifyPassword(hash, "Salah123") {
		t.Fatal("password salah harus ditolak")
	}
}

func TestRandomTokenAndHash(t *testing.T) {
	first, err := RandomToken(32)
	if err != nil {
		t.Fatalf("random: %v", err)
	}
	second, err := RandomToken(32)
	if err != nil {
		t.Fatalf("random: %v", err)
	}
	if first == second {
		t.Fatal("dua token acak tidak boleh sama")
	}
	if len(first) != 64 {
		t.Fatalf("token 32 byte harus 64 karakter hex, dapat %d", len(first))
	}
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(first) {
		t.Fatalf("token bukan hex: %s", first)
	}
	hash := SHA256Hex(first)
	if len(hash) != 64 || hash == first {
		t.Fatalf("hash SHA-256 tidak sesuai: %s", hash)
	}
	if SHA256Hex(first) != hash {
		t.Fatal("hash harus deterministik")
	}
}

func TestVerifyDummyPassword(t *testing.T) {
	VerifyDummyPassword("apa-saja")
}
