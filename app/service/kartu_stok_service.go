package service

import (
	"github.com/gofiber/fiber/v2"

	"stokku/app/model"
	"stokku/app/repository"
	"stokku/helper"
)

type KartuStokService struct {
	repo repository.KartuStokRepository
}

func NewKartuStokService(repo repository.KartuStokRepository) *KartuStokService {
	return &KartuStokService{repo: repo}
}

var stokSortable = map[string]bool{"id": true, "kode": true, "nama": true, "stok": true}

// Summary: ringkasan stok semua barang
func (s *KartuStokService) Summary(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	q := helper.ParseListQuery(c, stokSortable)
	items, total, err := s.repo.Summary(ctx, q)
	if err != nil {
		return translateError(c, err, "kartu stok", "gagal mengambil ringkasan stok")
	}
	return helper.SuccessList(c, "ringkasan stok berhasil diambil", items, &model.Meta{
		Page: q.Page, Limit: q.Limit, Total: total,
		TotalPages: CountTotalPages(total, q.Limit),
	})
}

// History: riwayat mutasi (masuk/keluar/saldo) satu barang
func (s *KartuStokService) History(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	barangID, ok := helper.ParamInt(c, "barang_id")
	if !ok {
		return helper.Fail(c, fiber.StatusBadRequest, "barang_id harus berupa angka positif")
	}
	q := helper.ParseListQuery(c, map[string]bool{"id": true})
	barang, riwayat, total, err := s.repo.History(ctx, barangID, q)
	if err != nil {
		return translateError(c, err, "barang", "gagal mengambil riwayat stok")
	}
	return helper.SuccessList(c, "riwayat stok berhasil diambil",
		model.KartuStokBarang{StokBarang: barang, Riwayat: riwayat},
		&model.Meta{
			Page: q.Page, Limit: q.Limit, Total: total,
			TotalPages: CountTotalPages(total, q.Limit),
		})
}
