package config

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"stokku/app/service"
	"stokku/helper"
	"stokku/middleware"
	"stokku/route"
)

// NewApp merakit Fiber, middleware, dan route
func NewApp(logger *slog.Logger, pool *pgxpool.Pool, svc *service.Services,
	jwt *helper.JWTManager, perms helper.PermissionSet) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      GetEnv("APP_NAME", "Stokku"),
		BodyLimit:    1 * 1024 * 1024,
		ErrorHandler: newErrorResponder(logger),
	})

	middleware.Register(app, logger, allowedOrigins())
	route.Register(app, route.Dependencies{
		Pool: pool, JWT: jwt, Permissions: perms, Services: svc,
	})

	// Penampung terakhir untuk URL yang tidak dikenal
	app.Use(func(c *fiber.Ctx) error {
		return helper.Fail(c, fiber.StatusNotFound, "endpoint tidak ditemukan")
	})
	return app
}

// allowedOrigins membaca ALLOWED_ORIGINS yang dipisah koma.
func allowedOrigins() []string {
	raw := GetEnv("ALLOWED_ORIGINS", "http://localhost:5173")
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		if origin := strings.TrimSpace(part); origin != "" {
			origins = append(origins, origin)
		}
	}
	return origins
}

// newErrorResponder: jaring pengaman terakhir agar format error tetap konsisten
func newErrorResponder(logger *slog.Logger) func(*fiber.Ctx, error) error {
	return func(c *fiber.Ctx, err error) error {
		status := fiber.StatusInternalServerError
		message := "terjadi error pada server"
		var fe *fiber.Error
		if errors.As(err, &fe) {
			status = fe.Code
			message = fe.Message
		}
		logger.Error("unhandled_error",
			slog.String("path", c.Path()),
			slog.Int("status", status),
			slog.String("error", err.Error()),
		)
		return helper.Fail(c, status, message)
	}
}
