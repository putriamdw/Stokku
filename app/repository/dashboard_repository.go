package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"stokku/app/model"
)

type DashboardRepository interface {
	Get(ctx context.Context) (model.Dashboard, error)
}

type dashboardRepository struct{ pool *pgxpool.Pool }

func NewDashboardRepository(pool *pgxpool.Pool) DashboardRepository {
	return &dashboardRepository{pool: pool}
}

func (r *dashboardRepository) Get(ctx context.Context) (model.Dashboard, error) {
	var d model.Dashboard
	err := r.pool.QueryRow(ctx,
		`SELECT
		   (SELECT COUNT(*) FROM barang WHERE is_active),
		   (SELECT COUNT(*) FROM vendor WHERE is_active),
		   (SELECT COUNT(*) FROM pengadaan WHERE status = 'diproses'),
		   (SELECT COUNT(*) FROM penjualan WHERE status = 'final' AND tanggal >= date_trunc('day', now()))`,
	).Scan(&d.JumlahBarang, &d.JumlahVendor, &d.PengadaanDiproses, &d.PenjualanFinalHariIni)
	if err != nil {
		return d, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT k.id, k.barang_id, k.jenis, k.jumlah, k.saldo, k.ref_tipe, k.ref_id, k.created_at,
		        b.kode, b.nama
		 FROM kartu_stok k JOIN barang b ON b.id = k.barang_id
		 ORDER BY k.id DESC LIMIT 5`)
	if err != nil {
		return d, err
	}
	defer rows.Close()

	d.AktivitasTerakhir = []model.AktivitasStok{}
	for rows.Next() {
		var a model.AktivitasStok
		if err := rows.Scan(&a.ID, &a.BarangID, &a.Jenis, &a.Jumlah, &a.Saldo,
			&a.RefTipe, &a.RefID, &a.CreatedAt, &a.KodeBarang, &a.NamaBarang); err != nil {
			return d, err
		}
		d.AktivitasTerakhir = append(d.AktivitasTerakhir, a)
	}
	return d, rows.Err()
}
