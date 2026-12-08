package middleware

import (
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"

	"stokku/helper"
)

// RequireAuth memeriksa Bearer token lalu menyimpan identitas di Locals.
func RequireAuth(jwt *helper.JWTManager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		raw, ok := bearerToken(c)
		if !ok {
			return unauthorized(c, "token autentikasi diperlukan")
		}
		user, err := jwt.Parse(raw)
		if errors.Is(err, helper.ErrExpiredToken) {
			return unauthorized(c, "access token kedaluwarsa")
		}
		if err != nil {
			return unauthorized(c, "access token tidak valid")
		}
		c.Locals(helper.LocalsAuthUser, user)
		return c.Next()
	}
}

type loginLimitEntry struct {
	failures int
	resetAt  time.Time
}

type loginLimit struct {
	mu      sync.Mutex
	entries map[string]loginLimitEntry
	window  time.Duration
	max     int
}

// LoginRateLimiter membatasi percobaan login gagal: 5 per menit per IP.
// Login sukses menghapus catatan gagal, sehingga pengguna sah tidak terkunci.
func LoginRateLimiter() fiber.Handler {
	state := &loginLimit{
		entries: make(map[string]loginLimitEntry),
		window:  time.Minute,
		max:     5,
	}
	return func(c *fiber.Ctx) error {
		key := c.IP()
		now := time.Now()

		state.mu.Lock()
		entry, ok := state.entries[key]
		if !ok || now.After(entry.resetAt) {
			entry = loginLimitEntry{resetAt: now.Add(state.window)}
			state.entries[key] = entry
		}
		if entry.failures >= state.max {
			state.mu.Unlock()
			c.Set(fiber.HeaderRetryAfter, "60")
			return helper.Fail(c, fiber.StatusTooManyRequests,
				"terlalu banyak percobaan login, coba lagi nanti")
		}
		state.mu.Unlock()

		err := c.Next()

		state.mu.Lock()
		if c.Response().StatusCode() < fiber.StatusBadRequest {
			delete(state.entries, key)
		} else {
			entry = state.entries[key]
			if entry.failures < state.max {
				entry.failures++
				state.entries[key] = entry
			}
		}
		state.mu.Unlock()

		return err
	}
}

func bearerToken(c *fiber.Ctx) (string, bool) {
	parts := strings.Fields(c.Get(fiber.HeaderAuthorization))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
		return "", false
	}
	return parts[1], true
}

func unauthorized(c *fiber.Ctx, message string) error {
	c.Set(fiber.HeaderWWWAuthenticate, `Bearer realm="api"`)
	return helper.Fail(c, fiber.StatusUnauthorized, message)
}
