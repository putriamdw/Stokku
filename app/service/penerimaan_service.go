package service

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"stokku/app/model"
	"stokku/app/repository"
	"stokku/helper"
)

type PenerimaanService struct {
	repo repository.PenerimaanRepository
}

func NewPenerimaanService(repo repository.PenerimaanRepository) *PenerimaanService {
	return &PenerimaanService{repo: repo}
}

var penerimaanSortable = map[string]bool{"id": true, "tanggal": true}

func (s *PenerimaanService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	q := helper.ParseListQuery(c, penerimaanSortable)
	items, total, err := s.repo.FindAll(ctx, q, c.QueryInt("pengadaan_id", 0))
	if err != nil {
		return translateError(c, err, "penerimaan", "gagal mengambil data penerimaan")
	}
	return helper.SuccessList(c, "daftar penerimaan berhasil diambil", items, &model.Meta{
		Page: q.Page, Limit: q.Limit, Total: total,
		TotalPages: CountTotalPages(total, q.Limit),
	})
}

func (s *PenerimaanService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	id, ok := helper.ParamID(c)
	if !ok {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}
	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, "penerimaan", "gagal mengambil data penerimaan")
	}
	return helper.Success(c, fiber.StatusOK, "penerimaan ditemukan", item)
}

func (s *PenerimaanService) Create(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	var req model.PenerimaanRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if errs := ValidatePenerimaan(req); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}
	// CekPenerimaan (aturan bisnis) dijalankan repository di dalam transaksi
	cek := func(status string, sisa map[int]int) error {
		return CekPenerimaan(status, sisa, req.Items)
	}
	current := helper.CurrentUser(c)
	item, err := s.repo.Create(ctx, req, current.UserID, cek)
	if err != nil {
		return translateError(c, err, "pengadaan", "gagal menyimpan penerimaan")
	}
	return helper.Created(c, "penerimaan berhasil dicatat", item,
		"/api/v1/penerimaan/"+strconv.Itoa(item.ID))
}
