package repository

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"stokku/app/model"
)

// PenerimaanCheck memeriksa aturan penerimaan. Dipanggil di dalam transaksi,
// setelah pengadaan terkunci. Aturannya milik service.
type PenerimaanCheck func(status string, sisa map[int]int) error

type PenerimaanRepository interface {
	FindAll(ctx context.Context, q model.ListQuery, pengadaanID int) ([]model.Penerimaan, int, error)
	FindByID(ctx context.Context, id int) (model.PenerimaanLengkap, error)
	Create(ctx context.Context, req model.PenerimaanRequest, userID int, cek PenerimaanCheck) (model.PenerimaanLengkap, error)
}

type penerimaanRepository struct{ pool *pgxpool.Pool }

func NewPenerimaanRepository(pool *pgxpool.Pool) PenerimaanRepository {
	return &penerimaanRepository{pool: pool}
}

var penerimaanSortColumns = map[string]string{"id": "id", "tanggal": "tanggal"}

func (r *penerimaanRepository) FindAll(ctx context.Context, q model.ListQuery, pengadaanID int) ([]model.Penerimaan, int, error) {
	where, args := "WHERE 1=1", []any{}
	if pengadaanID > 0 {
		args = append(args, pengadaanID)
		where += fmt.Sprintf(" AND pengadaan_id = $%d", len(args))
	}

	var total int
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM penerimaan "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, q.Limit, (q.Page-1)*q.Limit)
	sql := fmt.Sprintf(
		"SELECT id, pengadaan_id, user_id, tanggal FROM penerimaan %s ORDER BY %s %s LIMIT $%d OFFSET $%d",
		where, sortColumn(penerimaanSortColumns, q.Sort), orderDir(q.Order), len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.Penerimaan{}
	for rows.Next() {
		var p model.Penerimaan
		if err := rows.Scan(&p.ID, &p.PengadaanID, &p.UserID, &p.Tanggal); err != nil {
			return nil, 0, err
		}
		items = append(items, p)
	}
	return items, total, rows.Err()
}

func (r *penerimaanRepository) FindByID(ctx context.Context, id int) (model.PenerimaanLengkap, error) {
	var out model.PenerimaanLengkap
	err := r.pool.QueryRow(ctx,
		`SELECT pn.id, pn.pengadaan_id, pn.user_id, pn.tanggal, p.status
		 FROM penerimaan pn JOIN pengadaan p ON p.id = pn.pengadaan_id
		 WHERE pn.id = $1`, id,
	).Scan(&out.ID, &out.PengadaanID, &out.UserID, &out.Tanggal, &out.StatusPengadaan)
	if err != nil {
		return out, mapError(err)
	}

	rows, err := r.pool.Query(ctx,
		`SELECT d.id, d.penerimaan_id, d.barang_id, b.kode, b.nama, d.jumlah_terima, d.harga
		 FROM detail_penerimaan d JOIN barang b ON b.id = d.barang_id
		 WHERE d.penerimaan_id = $1 ORDER BY d.id`, id)
	if err != nil {
		return out, err
	}
	defer rows.Close()

	out.Items = []model.DetailPenerimaan{}
	for rows.Next() {
		var d model.DetailPenerimaan
		if err := rows.Scan(&d.ID, &d.PenerimaanID, &d.BarangID, &d.KodeBarang, &d.NamaBarang,
			&d.JumlahTerima, &d.Harga); err != nil {
			return out, err
		}
		out.Items = append(out.Items, d)
	}
	return out, rows.Err()
}

// Kunci pengadaan -> hitung sisa -> cek aturan -> header -> detail + kartu stok -> status selesai
func (r *penerimaanRepository) Create(ctx context.Context, req model.PenerimaanRequest, userID int, cek PenerimaanCheck) (model.PenerimaanLengkap, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return model.PenerimaanLengkap{}, err
	}
	defer tx.Rollback(ctx)

	// 1. Kunci pengadaan (kunci yang sama dengan edit detail pengadaan)
	var status string
	if err := tx.QueryRow(ctx,
		`SELECT status FROM pengadaan WHERE id = $1 FOR UPDATE`, req.PengadaanID).Scan(&status); err != nil {
		return model.PenerimaanLengkap{}, mapError(err)
	}

	// 2. Hitung sisa pesanan per barang
	items, err := findItems(ctx, tx, req.PengadaanID)
	if err != nil {
		return model.PenerimaanLengkap{}, err
	}
	sisa := make(map[int]int, len(items))
	for _, it := range items {
		sisa[it.BarangID] = it.Sisa
	}

	// 3. Aturan bisnis (dari service)
	if err := cek(status, sisa); err != nil {
		return model.PenerimaanLengkap{}, err
	}

	// 4. Header penerimaan
	var penerimaanID int
	err = tx.QueryRow(ctx,
		`INSERT INTO penerimaan (pengadaan_id, user_id)
		 SELECT $1::int, u.id FROM users u WHERE u.id = $2
		 RETURNING id`, req.PengadaanID, userID).Scan(&penerimaanID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.PenerimaanLengkap{}, ErrInvalidRef
	}
	if err != nil {
		return model.PenerimaanLengkap{}, mapError(err)
	}

	// 5. Detail + kartu stok. Diurutkan per barang agar urutan kunci baris konsisten
	terima := append([]model.ItemTerima(nil), req.Items...)
	sort.Slice(terima, func(i, j int) bool { return terima[i].BarangID < terima[j].BarangID })
	for _, it := range terima {
		var harga int64
		if err := tx.QueryRow(ctx,
			`SELECT harga FROM barang WHERE id = $1 FOR UPDATE`, it.BarangID).Scan(&harga); err != nil {
			return model.PenerimaanLengkap{}, mapError(err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO detail_penerimaan (penerimaan_id, barang_id, jumlah_terima, harga)
			 VALUES ($1, $2, $3, $4)`, penerimaanID, it.BarangID, it.JumlahTerima, harga); err != nil {
			return model.PenerimaanLengkap{}, mapError(err)
		}
		var saldo int
		if err := tx.QueryRow(ctx,
			`SELECT COALESCE((SELECT saldo FROM kartu_stok WHERE barang_id = $1 ORDER BY id DESC LIMIT 1), 0)`,
			it.BarangID).Scan(&saldo); err != nil {
			return model.PenerimaanLengkap{}, err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO kartu_stok (barang_id, jenis, jumlah, saldo, ref_tipe, ref_id)
			 VALUES ($1, 'masuk', $2, $3, 'penerimaan', $4)`,
			it.BarangID, it.JumlahTerima, saldo+it.JumlahTerima, penerimaanID); err != nil {
			return model.PenerimaanLengkap{}, mapError(err)
		}
	}

	// 6. Semua sisa 0 -> pengadaan selesai
	sesudah, err := findItems(ctx, tx, req.PengadaanID)
	if err != nil {
		return model.PenerimaanLengkap{}, err
	}
	lunas := len(sesudah) > 0
	for _, it := range sesudah {
		if it.Sisa > 0 {
			lunas = false
			break
		}
	}
	if lunas {
		if _, err := tx.Exec(ctx,
			`UPDATE pengadaan SET status = 'selesai' WHERE id = $1`, req.PengadaanID); err != nil {
			return model.PenerimaanLengkap{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return model.PenerimaanLengkap{}, err
	}
	return r.FindByID(ctx, penerimaanID)
}
