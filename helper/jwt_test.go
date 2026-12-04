package helper

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"stokku/app/model"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func newTestManager(ttl time.Duration) *JWTManager {
	return NewJWTManager(testSecret, "stokku", ttl)
}

func TestJWTValidToken(t *testing.T) {
	m := newTestManager(15 * time.Minute)
	raw, err := m.GenerateAccess(model.AuthUser{UserID: 7, Username: "kasir1", Role: "kasir"})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	got, err := m.Parse(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got.UserID != 7 || got.Username != "kasir1" || got.Role != "kasir" {
		t.Fatalf("claim tidak sesuai: %+v", got)
	}
}

func TestJWTExpiredToken(t *testing.T) {
	m := newTestManager(-time.Minute)
	raw, err := m.GenerateAccess(model.AuthUser{UserID: 1, Username: "admin", Role: "admin"})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if _, err := m.Parse(raw); !errors.Is(err, ErrExpiredToken) {
		t.Fatalf("harus ErrExpiredToken, dapat %v", err)
	}
}

func TestJWTWrongSecret(t *testing.T) {
	raw, err := newTestManager(time.Minute).
		GenerateAccess(model.AuthUser{UserID: 1, Username: "admin", Role: "admin"})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	other := NewJWTManager("abcdef0123456789abcdef0123456789", "stokku", time.Minute)
	if _, err := other.Parse(raw); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("harus ErrInvalidToken, dapat %v", err)
	}
}

func TestJWTRejectsAlgNone(t *testing.T) {
	token := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
		"sub":      "1",
		"username": "admin",
		"role":     "admin",
		"iss":      "stokku",
		"exp":      time.Now().Add(time.Minute).Unix(),
	})
	raw, err := token.SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("sign none: %v", err)
	}
	if _, err := newTestManager(time.Minute).Parse(raw); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("alg none harus ditolak, dapat %v", err)
	}
}

func TestJWTRejectsTamperedToken(t *testing.T) {
	m := newTestManager(time.Minute)
	raw, err := m.GenerateAccess(model.AuthUser{UserID: 1, Username: "admin", Role: "admin"})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		t.Fatalf("token tidak berisi 3 bagian")
	}
	sig := []byte(parts[2])
	idx := len(sig) / 2
	if sig[idx] == 'A' {
		sig[idx] = 'B'
	} else {
		sig[idx] = 'A'
	}
	tampered := parts[0] + "." + parts[1] + "." + string(sig)
	if _, err := m.Parse(tampered); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("token diubah harus ditolak, dapat %v", err)
	}
}

func TestJWTWrongIssuer(t *testing.T) {
	raw, err := newTestManager(time.Minute).
		GenerateAccess(model.AuthUser{UserID: 1, Username: "admin", Role: "admin"})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	other := NewJWTManager(testSecret, "bukan-stokku", time.Minute)
	if _, err := other.Parse(raw); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("issuer salah harus ditolak, dapat %v", err)
	}
}
