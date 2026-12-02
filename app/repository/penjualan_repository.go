package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"stokku/app/model"
)

// HargaJualFunc dan StokFunc adalah aturan bisnis milik service,
// diteruskan ke repository agar dijalankan di dalam transaksi
type HargaJualFunc func(harga int64, persen int) int64
type StokFunc func(saldo, jumlah int) error

type PenjualanRepository interface {
	FindAll(ctx context.Context, q model.ListQuery, status string) ([]model.Penjualan, int, error)
	FindByID(ctx context.Context, id int) (model.PenjualanLengkap, error)
	Create(ctx context.Context, req model.PenjualanRequest, hargaJual HargaJualFunc, cekStok StokFunc) (model.PenjualanLengkap, error)
	AddDetail(ctx context.Context, penjualanID int, it model.ItemJual, hargaJual HargaJualFunc, cekStok StokFunc) (model.PenjualanLengkap, error)
	DeleteDetail(ctx context.Context, penjualanID, detailID int) (model.PenjualanLengkap, error)
	Finalize(ctx context.Context, id int) (model.PenjualanLengkap, error)
	Delete(ctx context.Context, id int) error
}

type penjualanRepository struct{ pool *pgxpool.Pool }

func NewPenjualanRepository(pool *pgxpool.Pool) PenjualanRepository {
	return &penjualanRepository{pool: pool}
}

const penjualanSelect = `SELECT p.id, p.user_id, u.username, p.margin_id, m.persen,
	p.tanggal, p.status, p.total
	FROM penjualan p
	JOIN users u ON u.id = p.user_id
	JOIN margin_penjualan m ON m.id = p.margin_id`

func scanPenjualan(row scanner) (model.Penjualan, error) {
	var p model.Penjualan
	err := row.Scan(&p.ID, &p.UserID, &p.NamaKasir, &p.MarginID, &p.Persen,
		&p.Tanggal, &p.Status, &p.Total)
	return p, err
}

func penjualanItems(ctx context.Context, db queryer, id int) ([]model.DetailPenjualan, error) {
	rows, err := db.Query(ctx,
		`SELECT d.id, d.penjualan_id, d.barang_id, b.kode, b.nama, d.jumlah, d.harga_jual, d.subtotal
		 FROM detail_penjualan d JOIN barang b ON b.id = d.barang_id
		 WHERE d.penjualan_id = $1 ORDER BY d.id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []model.DetailPenjualan{}
	for rows.Next() {
		var d model.DetailPenjualan
		if err := rows.Scan(&d.ID, &d.PenjualanID, &d.BarangID, &d.KodeBarang, &d.NamaBarang,
			&d.Jumlah, &d.HargaJual, &d.Subtotal); err != nil {
			return nil, err
		}
		items = append(items, d)
	}
	return items, rows.Err()
}

func (r *penjualanRepository) FindByID(ctx context.Context, id int) (model.PenjualanLengkap, error) {
	head, err := scanPenjualan(r.pool.QueryRow(ctx, penjualanSelect+" WHERE p.id = $1", id))
	if err != nil {
		return model.PenjualanLengkap{}, mapError(err)
	}
	items, err := penjualanItems(ctx, r.pool, id)
	if err != nil {
		return model.PenjualanLengkap{}, err
	}
	return model.PenjualanLengkap{Penjualan: head, Items: items}, nil
}

var penjualanSortColumns = map[string]string{"id": "p.id", "tanggal": "p.tanggal", "total": "p.total"}

func (r *penjualanRepository) FindAll(ctx context.Context, q model.ListQuery, status string) ([]model.Penjualan, int, error) {
	where, args := "WHERE 1=1", []any{}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(" AND p.status = $%d", len(args))
	}
	if q.Search != "" {
		args = append(args, "%"+q.Search+"%")
		where += fmt.Sprintf(" AND u.username ILIKE $%d", len(args))
	}

	var total int
	countSQL := "SELECT COUNT(*) FROM penjualan p JOIN users u ON u.id = p.user_id " + where
	if err := r.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, q.Limit, (q.Page-1)*q.Limit)
	sql := fmt.Sprintf("%s %s ORDER BY %s %s LIMIT $%d OFFSET $%d",
		penjualanSelect, where, sortColumn(penjualanSortColumns, q.Sort), orderDir(q.Order),
		len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.Penjualan{}
	for rows.Next() {
		p, err := scanPenjualan(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, p)
	}
	return items, total, rows.Err()
}

// lockDraft mengunci baris penjualan dan memastikan masih draft
func lockDraft(ctx context.Context, tx pgx.Tx, id int) (marginID int, err error) {
	var status string
	if err := tx.QueryRow(ctx,
		`SELECT status, margin_id FROM penjualan WHERE id = $1 FOR UPDATE`, id,
	).Scan(&status, &marginID); err != nil {
		return 0, mapError(err)
	}
	if status != "draft" {
		return 0, &model.RuleError{Message: "penjualan sudah final, tidak bisa diubah"}
	}
	return marginID, nil
}

func recalcPenjualan(ctx context.Context, tx pgx.Tx, id int) error {
	_, err := tx.Exec(ctx,
		`UPDATE penjualan
		 SET total = COALESCE((SELECT SUM(subtotal) FROM detail_penjualan WHERE penjualan_id = $1), 0)
		 WHERE id = $1`, id)
	return err
}

// addItem menambah satu detail: cek stok dari kartu stok, harga jual dari margin penjualan ini
func addItem(ctx context.Context, tx pgx.Tx, penjualanID int, it model.ItemJual, hargaJual HargaJualFunc, cekStok StokFunc) error {
	marginID, err := lockDraft(ctx, tx, penjualanID)
	if err != nil {
		return err
	}
	var persen int
	if err := tx.QueryRow(ctx,
		`SELECT persen FROM margin_penjualan WHERE id = $1`, marginID).Scan(&persen); err != nil {
		return mapError(err)
	}
	var harga int64
	err = tx.QueryRow(ctx,
		`SELECT harga FROM barang WHERE id = $1 AND is_active`, it.BarangID).Scan(&harga)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidRef
	}
	if err != nil {
		return err
	}
	var saldo int
	if err := tx.QueryRow(ctx,
		`SELECT COALESCE((SELECT saldo FROM kartu_stok WHERE barang_id = $1 ORDER BY id DESC LIMIT 1), 0)`,
		it.BarangID).Scan(&saldo); err != nil {
		return err
	}
	if err := cekStok(saldo, it.Jumlah); err != nil {
		return err
	}
	hj := hargaJual(harga, persen)
	if _, err := tx.Exec(ctx,
		`INSERT INTO detail_penjualan (penjualan_id, barang_id, jumlah, harga_jual, subtotal)
		 VALUES ($1, $2, $3, $4, $5)`,
		penjualanID, it.BarangID, it.Jumlah, hj, int64(it.Jumlah)*hj); err != nil {
		return mapError(err)
	}
	return recalcPenjualan(ctx, tx, penjualanID)
}

// Create membuat draft (kasir + margin aktif) dan, bila ada, memasukkan keranjang
// dalam satu transaksi: salah satu item gagal -> semuanya dibatalkan
func (r *penjualanRepository) Create(ctx context.Context, req model.PenjualanRequest, hargaJual HargaJualFunc, cekStok StokFunc) (model.PenjualanLengkap, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return model.PenjualanLengkap{}, err
	}
	defer tx.Rollback(ctx)

	var marginID int
	if req.MarginID != nil {
		marginID = *req.MarginID
	} else {
		err := tx.QueryRow(ctx, `SELECT id FROM margin_penjualan WHERE is_active`).Scan(&marginID)
		if errors.Is(err, pgx.ErrNoRows) {
			return model.PenjualanLengkap{}, &model.RuleError{Message: "belum ada margin aktif"}
		}
		if err != nil {
			return model.PenjualanLengkap{}, err
		}
	}

	var id int
	err = tx.QueryRow(ctx,
		`INSERT INTO penjualan (user_id, margin_id)
		 SELECT u.id, m.id FROM users u, margin_penjualan m
		 WHERE u.id = $1 AND m.id = $2 AND m.is_active
		 RETURNING id`, req.UserID, marginID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.PenjualanLengkap{}, ErrInvalidRef
	}
	if err != nil {
		return model.PenjualanLengkap{}, mapError(err)
	}

	for _, it := range req.Items {
		if err := addItem(ctx, tx, id, it, hargaJual, cekStok); err != nil {
			return model.PenjualanLengkap{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return model.PenjualanLengkap{}, err
	}
	return r.FindByID(ctx, id)
}

func (r *penjualanRepository) AddDetail(ctx context.Context, penjualanID int, it model.ItemJual, hargaJual HargaJualFunc, cekStok StokFunc) (model.PenjualanLengkap, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return model.PenjualanLengkap{}, err
	}
	defer tx.Rollback(ctx)

	if err := addItem(ctx, tx, penjualanID, it, hargaJual, cekStok); err != nil {
		return model.PenjualanLengkap{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return model.PenjualanLengkap{}, err
	}
	return r.FindByID(ctx, penjualanID)
}

func (r *penjualanRepository) DeleteDetail(ctx context.Context, penjualanID, detailID int) (model.PenjualanLengkap, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return model.PenjualanLengkap{}, err
	}
	defer tx.Rollback(ctx)

	if _, err := lockDraft(ctx, tx, penjualanID); err != nil {
		return model.PenjualanLengkap{}, err
	}
	tag, err := tx.Exec(ctx,
		`DELETE FROM detail_penjualan WHERE id = $1 AND penjualan_id = $2`, detailID, penjualanID)
	if err != nil {
		return model.PenjualanLengkap{}, err
	}
	if tag.RowsAffected() == 0 {
		return model.PenjualanLengkap{}, ErrNotFound
	}
	if err := recalcPenjualan(ctx, tx, penjualanID); err != nil {
		return model.PenjualanLengkap{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return model.PenjualanLengkap{}, err
	}
	return r.FindByID(ctx, penjualanID)
}

// Finalize memanggil stored procedure: stok dicek ulang, kartu stok keluar ditulis,
// status menjadi final. Error RAISE EXCEPTION dari procedure menjadi *model.RuleError
func (r *penjualanRepository) Finalize(ctx context.Context, id int) (model.PenjualanLengkap, error) {
	var ada int
	if err := r.pool.QueryRow(ctx, `SELECT id FROM penjualan WHERE id = $1`, id).Scan(&ada); err != nil {
		return model.PenjualanLengkap{}, mapError(err)
	}
	if _, err := r.pool.Exec(ctx, `CALL sp_finalisasi_penjualan($1)`, id); err != nil {
		return model.PenjualanLengkap{}, mapError(err)
	}
	return r.FindByID(ctx, id)
}

// Delete menghapus penjualan, hanya bila masih draft
func (r *penjualanRepository) Delete(ctx context.Context, id int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := lockDraft(ctx, tx, id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM penjualan WHERE id = $1`, id); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
