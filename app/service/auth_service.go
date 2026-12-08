package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"stokku/app/model"
	"stokku/app/repository"
	"stokku/helper"
)

const errInvalidCredentials = "username atau password salah"

type AuthService struct {
	users      repository.UserRepository
	tokens     repository.TokenRepository
	jwt        *helper.JWTManager
	perms      helper.PermissionSet
	refreshTTL time.Duration
}

func NewAuthService(users repository.UserRepository, tokens repository.TokenRepository,
	jwt *helper.JWTManager, perms helper.PermissionSet, refreshTTL time.Duration) *AuthService {
	return &AuthService{users: users, tokens: tokens, jwt: jwt, perms: perms, refreshTTL: refreshTTL}
}

// Login memakai pesan yang sama untuk username tidak ada dan password salah.
func (s *AuthService) Login(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	req.Username = strings.TrimSpace(req.Username)
	if errs := ValidateLogin(req); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	user, err := s.users.FindByUsername(ctx, req.Username)
	if errors.Is(err, repository.ErrNotFound) {
		helper.VerifyDummyPassword(req.Password)
		return helper.Fail(c, fiber.StatusUnauthorized, errInvalidCredentials)
	}
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal memproses login")
	}
	if !helper.VerifyPassword(user.Password, req.Password) {
		return helper.Fail(c, fiber.StatusUnauthorized, errInvalidCredentials)
	}
	if !user.IsActive {
		return helper.Fail(c, fiber.StatusForbidden, "akun dinonaktifkan")
	}

	pair, err := s.issueTokenPair(ctx, user)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal membuat token")
	}
	return helper.Success(c, fiber.StatusOK, "login berhasil", pair)
}

// Refresh melakukan rotasi: token lama dicabut sebelum pasangan baru diterbitkan.
func (s *AuthService) Refresh(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if strings.TrimSpace(req.RefreshToken) == "" {
		return helper.FailValidation(c, map[string]string{"refresh_token": "wajib diisi"})
	}

	hash := helper.SHA256Hex(req.RefreshToken)
	stored, err := s.tokens.FindActive(ctx, hash)
	if errors.Is(err, repository.ErrNotFound) {
		return helper.Fail(c, fiber.StatusUnauthorized, "refresh token tidak valid")
	}
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal memproses refresh token")
	}

	user, err := s.users.FindByID(ctx, stored.UserID)
	if errors.Is(err, repository.ErrNotFound) {
		_ = s.tokens.Revoke(ctx, hash)
		return helper.Fail(c, fiber.StatusUnauthorized, "refresh token tidak valid")
	}
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal mengambil user")
	}
	if !user.IsActive {
		_ = s.tokens.Revoke(ctx, hash)
		return helper.Fail(c, fiber.StatusForbidden, "akun dinonaktifkan")
	}

	if err := s.tokens.Revoke(ctx, hash); err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal merotasi refresh token")
	}
	pair, err := s.issueTokenPair(ctx, user)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal membuat token")
	}
	return helper.Success(c, fiber.StatusOK, "token berhasil diperbarui", pair)
}

// Logout mencabut refresh token. Bersifat idempotent agar aman dipanggil ulang.
func (s *AuthService) Logout(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if strings.TrimSpace(req.RefreshToken) != "" {
		if err := s.tokens.Revoke(ctx, helper.SHA256Hex(req.RefreshToken)); err != nil {
			return helper.Fail(c, fiber.StatusInternalServerError, "gagal logout")
		}
	}
	return helper.Success(c, fiber.StatusOK, "logout berhasil", nil)
}

// Me mengembalikan profil terkini dan permission dari role di token.
func (s *AuthService) Me(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	current := helper.CurrentUser(c)
	user, err := s.users.FindByID(ctx, current.UserID)
	if errors.Is(err, repository.ErrNotFound) {
		return helper.Fail(c, fiber.StatusUnauthorized, "user tidak ditemukan")
	}
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal mengambil profil")
	}
	if !user.IsActive {
		return helper.Fail(c, fiber.StatusForbidden, "akun dinonaktifkan")
	}
	return helper.Success(c, fiber.StatusOK, "profil berhasil diambil", model.MeResponse{
		User:        user,
		Permissions: s.perms.PermissionsOf(current.Role),
	})
}

func (s *AuthService) issueTokenPair(ctx context.Context, user model.User) (model.TokenPair, error) {
	access, err := s.jwt.GenerateAccess(model.AuthUser{
		UserID: user.ID, Username: user.Username, Role: user.Role,
	})
	if err != nil {
		return model.TokenPair{}, err
	}
	refresh, err := helper.RandomToken(32)
	if err != nil {
		return model.TokenPair{}, err
	}
	expiresAt := time.Now().Add(s.refreshTTL)
	if err := s.tokens.Save(ctx, user.ID, helper.SHA256Hex(refresh), expiresAt); err != nil {
		return model.TokenPair{}, err
	}
	return model.TokenPair{
		AccessToken:  access,
		RefreshToken: refresh,
		TokenType:    "Bearer",
		ExpiresIn:    int(s.jwt.AccessTTL() / time.Second),
	}, nil
}
