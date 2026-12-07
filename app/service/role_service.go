package service

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"stokku/app/model"
	"stokku/app/repository"
	"stokku/helper"
)

type RoleService struct {
	roles repository.RoleRepository
}

func NewRoleService(roles repository.RoleRepository) *RoleService {
	return &RoleService{roles: roles}
}

func (s *RoleService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	items, err := s.roles.List(ctx)
	if err != nil {
		return translateError(c, err, "role", "gagal mengambil data role")
	}
	return helper.Success(c, fiber.StatusOK, "daftar role berhasil diambil", items)
}

func (s *RoleService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, ok := helper.ParamID(c)
	if !ok {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}
	role, err := s.roles.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, "role", "gagal mengambil data role")
	}
	return helper.Success(c, fiber.StatusOK, "role ditemukan", role)
}

func (s *RoleService) Create(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.CreateRoleRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	req.Name = strings.TrimSpace(req.Name)
	if errs := ValidateRoleName(req.Name); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}
	role, err := s.roles.Create(ctx, req.Name)
	if err != nil {
		return translateError(c, err, "role", "gagal menyimpan role")
	}
	return helper.Created(c, "role berhasil dibuat", role, "/api/v1/roles/"+strconv.Itoa(role.ID))
}

func (s *RoleService) Replace(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, ok := helper.ParamID(c)
	if !ok {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}
	existing, err := s.roles.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, "role", "gagal mengambil data role")
	}
	if !CanModifyRole(existing.Name) {
		return helper.Fail(c, fiber.StatusUnprocessableEntity, "role admin tidak boleh diubah")
	}

	var req model.ReplaceRoleRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	req.Name = strings.TrimSpace(req.Name)
	if errs := ValidateRoleName(req.Name); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}
	role, err := s.roles.Update(ctx, id, req.Name)
	if err != nil {
		return translateError(c, err, "role", "gagal memperbarui role")
	}
	return helper.Success(c, fiber.StatusOK, "role berhasil diperbarui", role)
}

func (s *RoleService) Delete(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, ok := helper.ParamID(c)
	if !ok {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}
	role, err := s.roles.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, "role", "gagal mengambil data role")
	}
	used, err := s.roles.CountUsers(ctx, id)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal memeriksa pemakaian role")
	}
	if allowed, reason := CanDeleteRole(role.Name, used); !allowed {
		return helper.Fail(c, fiber.StatusUnprocessableEntity, reason)
	}
	if err := s.roles.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrInvalidRef) {
			return helper.Fail(c, fiber.StatusUnprocessableEntity, "role masih dipakai user")
		}
		return translateError(c, err, "role", "gagal menghapus role")
	}
	return helper.NoContent(c)
}
