package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"stokku/app/repository"
	"stokku/app/service"
	"stokku/config"
	"stokku/database"
	"stokku/helper"
)

// main hanya berisi urutan perakitan
func main() {
	config.LoadEnv()
	logger := config.NewLogger()

	secret := config.GetEnv("JWT_SECRET", "")
	if len(secret) < 32 {
		logger.Error("JWT_SECRET tidak valid", slog.String("alasan", "minimal 32 karakter"))
		os.Exit(1)
	}
	accessTTL := time.Duration(config.GetEnvInt("JWT_ACCESS_TTL_MINUTES", 15)) * time.Minute
	if accessTTL <= 0 {
		accessTTL = 15 * time.Minute
	}
	refreshTTL := time.Duration(config.GetEnvInt("JWT_REFRESH_TTL_DAYS", 7)) * 24 * time.Hour
	if refreshTTL <= 0 {
		refreshTTL = 7 * 24 * time.Hour
	}
	jwtManager := helper.NewJWTManager(secret, config.GetEnv("JWT_ISSUER", "stokku"), accessTTL)

	pool, err := database.NewPool(context.Background())
	if err != nil {
		logger.Error("gagal terhubung ke database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	// Perakitan dari dalam ke luar: repository -> service
	roleRepo := repository.NewRoleRepository(pool)
	userRepo := repository.NewUserRepository(pool)
	tokenRepo := repository.NewTokenRepository(pool)

	permissionMap, err := roleRepo.LoadPermissions(context.Background())
	if err != nil {
		logger.Error("gagal memuat permission", slog.String("error", err.Error()))
		os.Exit(1)
	}
	perms := helper.NewPermissionSet(permissionMap)
	logger.Info("permission dimuat",
		slog.Int("jumlah_role", len(permissionMap)),
		slog.Any("role", perms.KnownRoles()),
	)

	svc := &service.Services{
		Auth:       service.NewAuthService(userRepo, tokenRepo, jwtManager, perms, refreshTTL),
		User:       service.NewUserService(userRepo, roleRepo, tokenRepo, perms),
		Role:       service.NewRoleService(roleRepo),
		Satuan:     service.NewSatuanService(repository.NewSatuanRepository(pool)),
		Barang:     service.NewBarangService(repository.NewBarangRepository(pool)),
		Vendor:     service.NewVendorService(repository.NewVendorRepository(pool)),
		Margin:     service.NewMarginService(repository.NewMarginRepository(pool)),
		Pengadaan:  service.NewPengadaanService(repository.NewPengadaanRepository(pool)),
		Penerimaan: service.NewPenerimaanService(repository.NewPenerimaanRepository(pool)),
		Penjualan:  service.NewPenjualanService(repository.NewPenjualanRepository(pool), userRepo, perms),
		KartuStok:  service.NewKartuStokService(repository.NewKartuStokRepository(pool)),
		Dashboard:  service.NewDashboardService(repository.NewDashboardRepository(pool)),
	}

	if err := svc.User.EnsureAdmin(context.Background(),
		config.GetEnv("ADMIN_USERNAME", ""),
		config.GetEnv("ADMIN_EMAIL", ""),
		config.GetEnv("ADMIN_PASSWORD", ""),
	); err != nil {
		logger.Error("gagal menyiapkan admin awal", slog.String("error", err.Error()))
		os.Exit(1)
	}

	app := config.NewApp(logger, pool, svc, jwtManager, perms)
	port := config.GetEnv("APP_PORT", "3000")

	go func() {
		if err := app.Listen(":" + port); err != nil {
			logger.Error("server berhenti", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()
	logger.Info("server berjalan", slog.String("port", port))

	// Graceful shutdown: tunggu Ctrl+C, beri waktu request yang sedang berjalan
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("sinyal berhenti diterima, menutup server")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(ctx); err != nil {
		logger.Error("gagal menutup server dengan rapi", slog.String("error", err.Error()))
	}
	logger.Info("server berhenti dengan rapi")
}
