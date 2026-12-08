package route

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"stokku/app/service"
	"stokku/helper"
	"stokku/middleware"
)

// Dependencies adalah semua yang dibutuhkan route agar bisa dirakit dari main.
type Dependencies struct {
	Pool        *pgxpool.Pool
	JWT         *helper.JWTManager
	Permissions helper.PermissionSet
	Services    *service.Services
}

// Register memetakan URL ke method service beserta penjaganya.
// Urutan penjaga: RequireJSON -> RequireAuth -> RequirePermission.
func Register(app *fiber.App, deps Dependencies) {
	api := app.Group("/api/v1")
	perms := deps.Permissions
	svc := deps.Services

	// Publik
	api.Get("/health", healthCheck(deps.Pool))

	// Publik: login (rate limit), refresh, logout. Hanya /auth/me yang butuh token.
	auth := api.Group("/auth", middleware.RequireJSON)
	auth.Post("/login", middleware.LoginRateLimiter(), svc.Auth.Login)
	auth.Post("/refresh", svc.Auth.Refresh)
	auth.Post("/logout", svc.Auth.Logout)
	auth.Get("/me", middleware.RequireAuth(deps.JWT), svc.Auth.Me)

	authOnly := middleware.RequireAuth(deps.JWT)
	require := func(permission string) fiber.Handler {
		return middleware.RequirePermission(perms, permission)
	}

	// User & role
	users := api.Group("/users", middleware.RequireJSON, authOnly)
	users.Get("/", require("user:list"), svc.User.List)
	users.Post("/", require("user:create"), svc.User.Create)
	// Hak GET/PUT/PATCH /users/:id bergantung data (pemilik) -> diperiksa di service.
	users.Get("/:id", svc.User.Get)
	users.Put("/:id", svc.User.Replace)
	users.Patch("/:id", svc.User.Patch)
	users.Delete("/:id", require("user:delete"), svc.User.Delete)
	users.Patch("/:id/role", require("role:assign"), svc.User.AssignRole)

	roles := api.Group("/roles", middleware.RequireJSON, authOnly, require("role:manage"))
	roles.Get("/", svc.Role.List)
	roles.Get("/:id", svc.Role.Get)
	roles.Post("/", svc.Role.Create)
	roles.Put("/:id", svc.Role.Replace)
	roles.Delete("/:id", svc.Role.Delete)

	// Data master
	satuan := api.Group("/satuan", middleware.RequireJSON, authOnly)
	satuan.Get("/", require("master:read"), svc.Satuan.List)
	satuan.Get("/:id", require("master:read"), svc.Satuan.Get)
	satuan.Post("/", require("master:write"), svc.Satuan.Create)
	satuan.Put("/:id", require("master:write"), svc.Satuan.Replace)
	satuan.Delete("/:id", require("master:write"), svc.Satuan.Delete)

	barang := api.Group("/barang", middleware.RequireJSON, authOnly)
	barang.Get("/", require("master:read"), svc.Barang.List)
	barang.Get("/:id", require("master:read"), svc.Barang.Get)
	barang.Post("/", require("master:write"), svc.Barang.Create)
	barang.Put("/:id", require("master:write"), svc.Barang.Replace)
	barang.Delete("/:id", require("master:write"), svc.Barang.Delete)

	vendor := api.Group("/vendor", middleware.RequireJSON, authOnly)
	vendor.Get("/", require("master:read"), svc.Vendor.List)
	vendor.Get("/:id", require("master:read"), svc.Vendor.Get)
	vendor.Post("/", require("master:write"), svc.Vendor.Create)
	vendor.Put("/:id", require("master:write"), svc.Vendor.Replace)
	vendor.Delete("/:id", require("master:write"), svc.Vendor.Delete)

	margin := api.Group("/margin", authOnly)
	margin.Get("/", require("master:read"), svc.Margin.List)
	margin.Get("/aktif", require("master:read"), svc.Margin.Active) // WAJIB sebelum "/:id"
	margin.Get("/:id", require("master:read"), svc.Margin.Get)
	margin.Post("/", middleware.RequireJSON, require("master:write"), svc.Margin.Create)
	margin.Put("/:id/aktifkan", require("master:write"), svc.Margin.Activate)

	// Pengadaan: user_id diambil dari token di service.
	pengadaan := api.Group("/pengadaan", middleware.RequireJSON, authOnly)
	pengadaan.Get("/", require("pengadaan:read"), svc.Pengadaan.List)
	pengadaan.Get("/belum-selesai", require("pengadaan:read"), svc.Pengadaan.Unfinished) // WAJIB sebelum "/:id"
	pengadaan.Get("/:id", require("pengadaan:read"), svc.Pengadaan.Get)
	pengadaan.Post("/", require("pengadaan:write"), svc.Pengadaan.Create)
	pengadaan.Post("/:id/detail", require("pengadaan:write"), svc.Pengadaan.AddDetail)
	pengadaan.Delete("/:id/detail/:detail_id", require("pengadaan:write"), svc.Pengadaan.DeleteDetail)
	pengadaan.Delete("/:id", require("pengadaan:write"), svc.Pengadaan.Delete)

	// Penerimaan: user_id diambil dari token di service.
	penerimaan := api.Group("/penerimaan", middleware.RequireJSON, authOnly)
	penerimaan.Get("/", require("penerimaan:read"), svc.Penerimaan.List)
	penerimaan.Get("/:id", require("penerimaan:read"), svc.Penerimaan.Get)
	penerimaan.Post("/", require("penerimaan:write"), svc.Penerimaan.Create)

	// Penjualan: pemilik dicek di service (CanAccessUser + penjualan:update:any).
	penjualan := api.Group("/penjualan", authOnly)
	penjualan.Get("/", require("penjualan:read"), svc.Penjualan.List)
	penjualan.Get("/:id", require("penjualan:read"), svc.Penjualan.Get)
	penjualan.Post("/", middleware.RequireJSON, require("penjualan:write"), svc.Penjualan.Create)
	penjualan.Post("/:id/detail", middleware.RequireJSON, require("penjualan:write"), svc.Penjualan.AddDetail)
	penjualan.Post("/:id/finalisasi", require("penjualan:write"), svc.Penjualan.Finalize)
	penjualan.Delete("/:id/detail/:detail_id", require("penjualan:write"), svc.Penjualan.DeleteDetail)
	penjualan.Delete("/:id", require("penjualan:write"), svc.Penjualan.Delete)

	kartuStok := api.Group("/kartu-stok", authOnly)
	kartuStok.Get("/", require("kartu_stok:read"), svc.KartuStok.Summary)
	kartuStok.Get("/:barang_id", require("kartu_stok:read"), svc.KartuStok.History)

	api.Get("/dashboard", authOnly, require("dashboard:read"), svc.Dashboard.Get)
}

func healthCheck(pool *pgxpool.Pool) func(*fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			return helper.Fail(c, fiber.StatusServiceUnavailable, "database tidak dapat dihubungi")
		}
		return helper.Success(c, fiber.StatusOK, "server dan database berjalan", nil)
	}
}
