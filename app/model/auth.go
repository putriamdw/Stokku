package model

import "time"

// LoginRequest adalah body POST /auth/login
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// RefreshRequest adalah body POST /auth/refresh dan /auth/logout
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// TokenPair adalah respons login/refresh. Token asli hanya dikirim sekali.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

// AuthUser adalah identitas dari claim JWT, disimpan di Locals.
type AuthUser struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

// MeResponse adalah respons GET /auth/me.
type MeResponse struct {
	User        User     `json:"user"`
	Permissions []string `json:"permissions"`
}

// RefreshToken adalah baris refresh_tokens (internal). Hash tidak pernah dikirim.
type RefreshToken struct {
	ID        int        `json:"-"`
	UserID    int        `json:"-"`
	TokenHash string     `json:"-"`
	ExpiresAt time.Time  `json:"-"`
	RevokedAt *time.Time `json:"-"`
	CreatedAt time.Time  `json:"-"`
}
