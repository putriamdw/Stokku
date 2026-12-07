package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"stokku/app/model"
	"stokku/app/repository"
	"stokku/helper"
)

type UserService struct {
	users  repository.UserRepository
	roles  repository.RoleRepository
	tokens repository.TokenRepository
	perms  helper.PermissionSet
}

func NewUserService(users repository.UserRepository, roles repository.RoleRepository,
	tokens repository.TokenRepository, perms helper.PermissionSet) *UserService {
	return &UserService{users: users, roles: roles, tokens: tokens, perms: perms}
}

var userSortable = map[string]bool{
	"id": true, "username": true, "email": true, "created_at": true,
}

func (s *UserService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	q := helper.ParseListQuery(c, userSortable)
	items, total, err := s.users.FindAll(ctx, q)
	if err != nil {
		return translateError(c, err, "user", "gagal mengambil data user")
	}
	return helper.SuccessList(c, "daftar user berhasil diambil", items, &model.Meta{
		Page: q.Page, Limit: q.Limit, Total: total,
		TotalPages: CountTotalPages(total, q.Limit),
	})
}

// Get memeriksa hak sebelum data diambil (403 tidak membocorkan keberadaan id).
func (s *UserService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, ok := helper.ParamID(c)
	if !ok {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}
	current := helper.CurrentUser(c)
	if !CanAccessUser(current, id, s.perms, "user:read:any") {
		return helper.Fail(c, fiber.StatusForbidden, "anda tidak berhak melihat user ini")
	}
	user, err := s.users.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, "user", "gagal mengambil data user")
	}
	return helper.Success(c, fiber.StatusOK, "user ditemukan", user)
}

func (s *UserService) Create(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(req.Email)
	req.Role = strings.TrimSpace(req.Role)
	if errs := ValidateCreateUser(req); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	role, err := s.roles.FindByName(ctx, req.Role)
	if errors.Is(err, repository.ErrNotFound) {
		return helper.FailValidation(c, map[string]string{"role": "role tidak dikenal"})
	}
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal memeriksa role")
	}
	hash, err := helper.HashPassword(req.Password)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal memproses password")
	}
	user, err := s.users.Create(ctx, model.User{
		RoleID: role.ID, Username: req.Username, Email: req.Email,
		Password: hash, IsActive: true,
	})
	if err != nil {
		return translateError(c, err, "user", "gagal menyimpan user")
	}
	return helper.Created(c, "user berhasil dibuat", user,
		"/api/v1/users/"+strconv.Itoa(user.ID))
}

func (s *UserService) Replace(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, ok := helper.ParamID(c)
	if !ok {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}
	current := helper.CurrentUser(c)
	if !CanAccessUser(current, id, s.perms, "user:update:any") {
		return helper.Fail(c, fiber.StatusForbidden, "anda tidak berhak mengubah user ini")
	}

	var req model.ReplaceUserRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(req.Email)
	if errs := ValidateReplaceUser(req); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	existing, err := s.users.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, "user", "gagal mengambil data user")
	}
	if req.IsActive != nil && *req.IsActive != existing.IsActive &&
		!s.perms.Can(current.Role, "user:update:any") {
		return helper.Fail(c, fiber.StatusForbidden,
			"hanya admin yang boleh mengubah status aktif user")
	}
	existing.Username = req.Username
	existing.Email = req.Email
	if req.IsActive != nil {
		existing.IsActive = *req.IsActive
	}

	passwordChanged := false
	if req.Password != nil && *req.Password != "" {
		hash, err := helper.HashPassword(*req.Password)
		if err != nil {
			return helper.Fail(c, fiber.StatusInternalServerError, "gagal memproses password")
		}
		existing.Password = hash
		passwordChanged = true
	}

	updated, err := s.users.Update(ctx, existing)
	if err != nil {
		return translateError(c, err, "user", "gagal memperbarui user")
	}
	if passwordChanged {
		if err := s.tokens.RevokeAllForUser(ctx, id); err != nil {
			return helper.Fail(c, fiber.StatusInternalServerError, "gagal mencabut token user")
		}
	}
	return helper.Success(c, fiber.StatusOK, "user berhasil diperbarui", updated)
}

func (s *UserService) Patch(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, ok := helper.ParamID(c)
	if !ok {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}
	current := helper.CurrentUser(c)
	if !CanAccessUser(current, id, s.perms, "user:update:any") {
		return helper.Fail(c, fiber.StatusForbidden, "anda tidak berhak mengubah user ini")
	}

	var req model.PatchUserRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if IsEmptyPatchUser(req) {
		return helper.FailValidation(c, map[string]string{"body": "tidak ada field yang diubah"})
	}
	if req.Username != nil {
		trimmed := strings.TrimSpace(*req.Username)
		req.Username = &trimmed
	}
	if req.Email != nil {
		trimmed := strings.TrimSpace(*req.Email)
		req.Email = &trimmed
	}
	if errs := ValidatePatchUser(req); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	existing, err := s.users.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, "user", "gagal mengambil data user")
	}
	if req.IsActive != nil && *req.IsActive != existing.IsActive &&
		!s.perms.Can(current.Role, "user:update:any") {
		return helper.Fail(c, fiber.StatusForbidden,
			"hanya admin yang boleh mengubah status aktif user")
	}
	existing = ApplyPatchUser(existing, req)

	passwordChanged := false
	if req.Password != nil && *req.Password != "" {
		hash, err := helper.HashPassword(*req.Password)
		if err != nil {
			return helper.Fail(c, fiber.StatusInternalServerError, "gagal memproses password")
		}
		existing.Password = hash
		passwordChanged = true
	}

	updated, err := s.users.Update(ctx, existing)
	if err != nil {
		return translateError(c, err, "user", "gagal memperbarui user")
	}
	if passwordChanged {
		if err := s.tokens.RevokeAllForUser(ctx, id); err != nil {
			return helper.Fail(c, fiber.StatusInternalServerError, "gagal mencabut token user")
		}
	}
	return helper.Success(c, fiber.StatusOK, "user berhasil diperbarui", updated)
}

func (s *UserService) Delete(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, ok := helper.ParamID(c)
	if !ok {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}
	current := helper.CurrentUser(c)
	if !CanDeleteUser(current, id) {
		return helper.Fail(c, fiber.StatusForbidden, "tidak boleh menghapus akun sendiri")
	}
	if err := s.users.Deactivate(ctx, id); err != nil {
		return translateError(c, err, "user", "gagal menonaktifkan user")
	}
	if err := s.tokens.RevokeAllForUser(ctx, id); err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal mencabut token user")
	}
	return helper.NoContent(c)
}

func (s *UserService) AssignRole(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, ok := helper.ParamID(c)
	if !ok {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}
	current := helper.CurrentUser(c)

	var req model.AssignRoleRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	req.Role = strings.TrimSpace(req.Role)
	if errs := ValidateAssignRole(current, id, req); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	role, err := s.roles.FindByName(ctx, req.Role)
	if errors.Is(err, repository.ErrNotFound) {
		return helper.FailValidation(c, map[string]string{"role": "role tidak dikenal"})
	}
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal memeriksa role")
	}
	user, err := s.users.UpdateRole(ctx, id, role.ID)
	if err != nil {
		return translateError(c, err, "user", "gagal mengubah role user")
	}
	return helper.Success(c, fiber.StatusOK, "role user berhasil diubah", user)
}

// EnsureAdmin membuat admin awal dari env bila belum ada user ber-role admin.
func (s *UserService) EnsureAdmin(ctx context.Context, username, email, password string) error {
	exists, err := s.users.ExistsAdmin(ctx)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	if msg := ValidateUsername(username); msg != "" {
		return fmt.Errorf("ADMIN_USERNAME tidak valid: %s", msg)
	}
	if msg := ValidateEmail(email); msg != "" {
		return fmt.Errorf("ADMIN_EMAIL tidak valid: %s", msg)
	}
	if msg := CheckPasswordStrength(password); msg != "" {
		return fmt.Errorf("ADMIN_PASSWORD tidak valid: %s", msg)
	}
	role, err := s.roles.FindByName(ctx, "admin")
	if err != nil {
		return fmt.Errorf("role admin tidak ditemukan: %w", err)
	}
	hash, err := helper.HashPassword(password)
	if err != nil {
		return err
	}
	_, err = s.users.Create(ctx, model.User{
		RoleID: role.ID, Username: username, Email: email,
		Password: hash, IsActive: true,
	})
	return err
}
