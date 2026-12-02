package service

import (
	"github.com/gofiber/fiber/v2"

	"stokku/app/repository"
	"stokku/helper"
)

type DashboardService struct {
	repo repository.DashboardRepository
}

func NewDashboardService(repo repository.DashboardRepository) *DashboardService {
	return &DashboardService{repo: repo}
}

func (s *DashboardService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	item, err := s.repo.Get(ctx)
	if err != nil {
		return translateError(c, err, "dashboard", "gagal mengambil data dashboard")
	}
	return helper.Success(c, fiber.StatusOK, "dashboard berhasil diambil", item)
}
