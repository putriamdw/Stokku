package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"stokku/app/model"
)

type KartuStokRepository interface {
	Summary(ctx context.Context, q model.ListQuery) ([]model.StokBarang, int, error)
	History(ctx context.Context, barangID int, q model.ListQuery) (model.StokBarang, []model.MutasiStok, int, error)
}

type kartuStokRepository struct{ pool *pgxpool.Pool }

func NewKartuStokRepository(pool *pgxpool.Pool) KartuStokRepository {
	return &kartuStokRepository{pool: pool}
}

const stokSelect = `SELECT barang_id, kode, nama, nama_satuan, harga, stok FROM v_stok_barang`

var stokSortColumns = map[string]string{
	"id": "barang_id", "kode": "kode", "nama": "nama", "stok": "stok",
}

// Summary membaca ringkasan stok semua barang dari view v_stok_barang
func (r *kartuStokRepository) Summary(ctx context.Context, q model.ListQuery) ([]model.StokBarang, int, error) {
	where, args := "WHERE 1=1", []any{}
	if q.Search != "" {
		args = append(args, "%"+q.Search+"%")
		where += fmt.Sprintf(" AND (kode ILIKE $%d OR nama ILIKE $%d)", len(args), len(args))
	}

	var total int
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM v_stok_barang "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, q.Limit, (q.Page-1)*q.Limit)
	sql := fmt.Sprintf("%s %s ORDER BY %s %s LIMIT $%d OFFSET $%d",
		stokSelect, where, sortColumn(stokSortColumns, q.Sort), orderDir(q.Order),
		len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.StokBarang{}
	for rows.Next() {
		var s model.StokBarang
		if err := rows.Scan(&s.BarangID, &s.Kode, &s.Nama, &s.NamaSatuan, &s.Harga, &s.Stok); err != nil {
			return nil, 0, err
		}
		items = append(items, s)
	}
	return items, total, rows.Err()
}

// History: ringkasan satu barang + riwayat mutasi (terbaru dulu, berpaginasi)
func (r *kartuStokRepository) History(ctx context.Context, barangID int, q model.ListQuery) (model.StokBarang, []model.MutasiStok, int, error) {
	var s model.StokBarang
	err := r.pool.QueryRow(ctx, stokSelect+" WHERE barang_id = $1", barangID).
		Scan(&s.BarangID, &s.Kode, &s.Nama, &s.NamaSatuan, &s.Harga, &s.Stok)
	if err != nil {
		return s, nil, 0, mapError(err)
	}

	var total int
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM kartu_stok WHERE barang_id = $1`, barangID).Scan(&total); err != nil {
		return s, nil, 0, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT id, barang_id, jenis, jumlah, saldo, ref_tipe, ref_id, created_at
		 FROM kartu_stok WHERE barang_id = $1 ORDER BY id DESC LIMIT $2 OFFSET $3`,
		barangID, q.Limit, (q.Page-1)*q.Limit)
	if err != nil {
		return s, nil, 0, err
	}
	defer rows.Close()

	riwayat := []model.MutasiStok{}
	for rows.Next() {
		var m model.MutasiStok
		if err := rows.Scan(&m.ID, &m.BarangID, &m.Jenis, &m.Jumlah, &m.Saldo,
			&m.RefTipe, &m.RefID, &m.CreatedAt); err != nil {
			return s, nil, 0, err
		}
		riwayat = append(riwayat, m)
	}
	return s, riwayat, total, rows.Err()
}
