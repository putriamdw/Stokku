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

// Register memetakan URL ke method service
func Register(app *fiber.App, pool *pgxpool.Pool, svc *service.Services) {
	api := app.Group("/api/v1")
	api.Get("/health", healthCheck(pool))

	satuan := api.Group("/satuan", middleware.RequireJSON)
	satuan.Get("/", svc.Satuan.List)
	satuan.Get("/:id", svc.Satuan.Get)
	satuan.Post("/", svc.Satuan.Create)
	satuan.Put("/:id", svc.Satuan.Replace)
	satuan.Delete("/:id", svc.Satuan.Delete)

	barang := api.Group("/barang", middleware.RequireJSON)
	barang.Get("/", svc.Barang.List)
	barang.Get("/:id", svc.Barang.Get)
	barang.Post("/", svc.Barang.Create)
	barang.Put("/:id", svc.Barang.Replace)
	barang.Delete("/:id", svc.Barang.Delete)

	vendor := api.Group("/vendor", middleware.RequireJSON)
	vendor.Get("/", svc.Vendor.List)
	vendor.Get("/:id", svc.Vendor.Get)
	vendor.Post("/", svc.Vendor.Create)
	vendor.Put("/:id", svc.Vendor.Replace)
	vendor.Delete("/:id", svc.Vendor.Delete)

	margin := api.Group("/margin")
	margin.Get("/", svc.Margin.List)
	margin.Get("/aktif", svc.Margin.Active)
	margin.Get("/:id", svc.Margin.Get)
	margin.Post("/", middleware.RequireJSON, svc.Margin.Create)
	margin.Put("/:id/aktifkan", svc.Margin.Activate)

	pengadaan := api.Group("/pengadaan", middleware.RequireJSON)
	pengadaan.Get("/", svc.Pengadaan.List)
	pengadaan.Get("/belum-selesai", svc.Pengadaan.Unfinished) // WAJIB sebelum "/:id"
	pengadaan.Get("/:id", svc.Pengadaan.Get)
	pengadaan.Post("/", svc.Pengadaan.Create)
	pengadaan.Post("/:id/detail", svc.Pengadaan.AddDetail)
	pengadaan.Delete("/:id/detail/:detail_id", svc.Pengadaan.DeleteDetail)
	pengadaan.Delete("/:id", svc.Pengadaan.Delete)

	penerimaan := api.Group("/penerimaan", middleware.RequireJSON)
	penerimaan.Get("/", svc.Penerimaan.List)
	penerimaan.Get("/:id", svc.Penerimaan.Get)
	penerimaan.Post("/", svc.Penerimaan.Create)

	penjualan := api.Group("/penjualan")
	penjualan.Get("/", svc.Penjualan.List)
	penjualan.Get("/:id", svc.Penjualan.Get)
	penjualan.Post("/", middleware.RequireJSON, svc.Penjualan.Create)
	penjualan.Post("/:id/detail", middleware.RequireJSON, svc.Penjualan.AddDetail)
	penjualan.Post("/:id/finalisasi", svc.Penjualan.Finalize)
	penjualan.Delete("/:id/detail/:detail_id", svc.Penjualan.DeleteDetail)
	penjualan.Delete("/:id", svc.Penjualan.Delete)

	kartuStok := api.Group("/kartu-stok")
	kartuStok.Get("/", svc.KartuStok.Summary)
	kartuStok.Get("/:barang_id", svc.KartuStok.History)

	api.Get("/dashboard", svc.Dashboard.Get)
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
