package service

import (
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"

	"stokku/app/model"
	"stokku/app/repository"
	"stokku/helper"
)

type PenjualanService struct {
	repo repository.PenjualanRepository
}

func NewPenjualanService(repo repository.PenjualanRepository) *PenjualanService {
	return &PenjualanService{repo: repo}
}

var penjualanSortable = map[string]bool{"id": true, "tanggal": true, "total": true}

func (s *PenjualanService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	q := helper.ParseListQuery(c, penjualanSortable)
	status := c.Query("status")
	if status != "" && !IsValidStatusPenjualan(status) {
		return helper.Fail(c, fiber.StatusBadRequest, "status harus draft atau final")
	}
	items, total, err := s.repo.FindAll(ctx, q, status)
	if err != nil {
		return translateError(c, err, "penjualan", "gagal mengambil data penjualan")
	}
	return helper.SuccessList(c, "daftar penjualan berhasil diambil", items, &model.Meta{
		Page: q.Page, Limit: q.Limit, Total: total,
		TotalPages: CountTotalPages(total, q.Limit),
	})
}

func (s *PenjualanService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	id, ok := helper.ParamID(c)
	if !ok {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}
	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(c, err, "penjualan", "gagal mengambil data penjualan")
	}
	return helper.Success(c, fiber.StatusOK, "penjualan ditemukan", item)
}

func (s *PenjualanService) Create(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	var req model.PenjualanRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if errs := ValidatePenjualan(req); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}
	item, err := s.repo.Create(ctx, req, HitungHargaJual, CekStok)
	if errors.Is(err, repository.ErrDuplicate) {
		return helper.Fail(c, fiber.StatusConflict, "barang duplikat pada keranjang")
	}
	if err != nil {
		return translateError(c, err, "penjualan", "gagal menyimpan penjualan")
	}
	return helper.Created(c, "penjualan berhasil dibuat", item,
		"/api/v1/penjualan/"+strconv.Itoa(item.ID))
}

func (s *PenjualanService) AddDetail(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	id, ok := helper.ParamID(c)
	if !ok {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}
	var req model.DetailPenjualanRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if errs := ValidateDetailPenjualan(req); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}
	item, err := s.repo.AddDetail(ctx, id,
		model.ItemJual{BarangID: req.BarangID, Jumlah: req.Jumlah}, HitungHargaJual, CekStok)
	if errors.Is(err, repository.ErrDuplicate) {
		return helper.Fail(c, fiber.StatusConflict, "barang sudah ada pada penjualan ini")
	}
	if err != nil {
		return translateError(c, err, "penjualan", "gagal menambah barang ke penjualan")
	}
	return helper.Created(c, "barang berhasil ditambahkan ke penjualan", item,
		"/api/v1/penjualan/"+strconv.Itoa(id))
}

func (s *PenjualanService) DeleteDetail(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	id, ok := helper.ParamInt(c, "id")
	detailID, ok2 := helper.ParamInt(c, "detail_id")
	if !ok || !ok2 {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}
	item, err := s.repo.DeleteDetail(ctx, id, detailID)
	if errors.Is(err, repository.ErrNotFound) {
		return helper.Fail(c, fiber.StatusNotFound, "penjualan atau detail tidak ditemukan")
	}
	if err != nil {
		return translateError(c, err, "penjualan", "gagal menghapus detail penjualan")
	}
	return helper.Success(c, fiber.StatusOK, "detail berhasil dihapus", item)
}

func (s *PenjualanService) Finalize(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	id, ok := helper.ParamID(c)
	if !ok {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}
	item, err := s.repo.Finalize(ctx, id)
	if err != nil {
		return translateError(c, err, "penjualan", "gagal memfinalisasi penjualan")
	}
	return helper.Success(c, fiber.StatusOK, "penjualan berhasil difinalisasi", item)
}

func (s *PenjualanService) Delete(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()
	id, ok := helper.ParamID(c)
	if !ok {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return translateError(c, err, "penjualan", "gagal menghapus penjualan")
	}
	return helper.NoContent(c)
}