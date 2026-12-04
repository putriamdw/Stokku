package helper

import (
	"github.com/gofiber/fiber/v2"

	"stokku/app/model"
)

// LocalsAuthUser adalah kunci Locals untuk identitas hasil RequireAuth.
const LocalsAuthUser = "auth_user"

// CurrentUser membaca identitas dari Locals. Nilai nol bila belum terautentikasi.
func CurrentUser(c *fiber.Ctx) model.AuthUser {
	user, _ := c.Locals(LocalsAuthUser).(model.AuthUser)
	return user
}
