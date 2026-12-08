package middleware

import (
	"github.com/gofiber/fiber/v2"

	"stokku/helper"
)

// RequirePermission menolak role yang tidak memiliki permission (fail closed).
func RequirePermission(perms helper.PermissionSet, permission string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user := helper.CurrentUser(c)
		if user.UserID < 1 {
			return unauthorized(c, "token autentikasi diperlukan")
		}
		if !perms.Can(user.Role, permission) {
			return helper.Fail(c, fiber.StatusForbidden,
				"anda tidak memiliki akses untuk tindakan ini")
		}
		return c.Next()
	}
}

// RequireRole disediakan sebagai pembanding; route memakai RequirePermission.
func RequireRole(roles ...string) fiber.Handler {
	allowed := make(map[string]bool, len(roles))
	for _, role := range roles {
		allowed[role] = true
	}
	return func(c *fiber.Ctx) error {
		user := helper.CurrentUser(c)
		if user.UserID < 1 {
			return unauthorized(c, "token autentikasi diperlukan")
		}
		if !allowed[user.Role] {
			return helper.Fail(c, fiber.StatusForbidden,
				"anda tidak memiliki akses untuk tindakan ini")
		}
		return c.Next()
	}
}
