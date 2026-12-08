# Stokku

Sistem Informasi Pengadaan, Penerimaan, dan Penjualan Barang dengan Kartu Stok.

Repositori: https://github.com/putriamdw/Stokku

## Deskripsi

Stokku membantu pemilik usaha mencatat pengadaan barang ke vendor, penerimaan barang secara bertahap, penjualan barang, dan mutasi stok dalam satu alur yang saling terhubung. Pengadaan menyimpan harga beli pada saat pesanan dibuat, penerimaan menambah saldo melalui kartu stok, dan penjualan mengurangi saldo setelah finalisasi. Harga jual dihitung dari harga barang ditambah persentase margin yang aktif.

Stokku dirancang sebagai backend REST API (Go). Data master dikelola lebih dahulu, lalu transaksi dibangun di atas data tersebut. Pendekatan ini membuat aturan bisnis dapat diuji secara terpisah dan memudahkan pengembangan antarmuka di masa depan tanpa mengubah kontrak inti. Autentikasi JWT, otorisasi berbasis permission, data master, pengadaan, penerimaan, penjualan, kartu stok, dan dashboard sudah berjalan utuh dan diuji end-to-end.

## Role dan Hak Akses

| Role | Hak Akses Utama | Batasan |
|---|---|---|
| Admin | Mengelola role, user, satuan, barang, vendor, dan margin, melihat seluruh transaksi. | Tidak boleh menghapus role admin atau role yang masih dipakai user. |
| Gudang | Membuat pengadaan, mencatat penerimaan, melihat barang, vendor, dan kartu stok. | Tidak mengelola user, role, margin, dan penjualan. |
| Kasir | Membuat penjualan, menambah detail, finalisasi, melihat barang, margin aktif, dan kartu stok. | Tidak mengubah data master dan pengadaan. |

Role disimpan pada tabel `roles` dan permission pada `role_permissions`; keduanya di-seed oleh `migrations/002_auth_rbac.sql`. Middleware memeriksa Bearer token lalu permission per endpoint. Identitas pembuat transaksi selalu diambil dari token, bukan dari body.

### Autentikasi dan Otorisasi

- Login menghasilkan access token HS256 berumur 15 menit dan refresh token opaque berumur 7 hari. Refresh token disimpan sebagai hash SHA-256 dan dirotasi setiap kali dipakai; logout atau perubahan password/status akun mencabutnya.
- Access token membawa `sub`, `username`, `role`, `iss`, `iat`, dan `exp`. Role dibaca dari token, sehingga perubahan role baru berlaku setelah login ulang.
- Endpoint terlindungi memakai header `Authorization: Bearer <access_token>`. Tanpa token → `401` + `WWW-Authenticate`; token valid tanpa permission → `403`.
- Password di-hash dengan bcrypt cost 12, minimal 8 karakter, dan tidak pernah dikembalikan di response.
- Login dibatasi 5 percobaan gagal per menit per IP (`429` + `Retry-After`); login sukses menghapus catatan gagal.
- Permission yang dipakai: `user:*`, `role:*`, `master:*`, `pengadaan:*`, `penerimaan:*`, `penjualan:*`, `penjualan:update:any`, `kartu_stok:read`, dan `dashboard:read`.

## Fitur

| No | Fitur | Role | Status |
|---|---|---|---|
| 1 | Login, refresh, logout, dan profil pengguna | Semua | Terimplementasi |
| 2 | Kelola data master: role, user, satuan, barang, vendor, margin | Admin | Terimplementasi |
| 3 | Pengadaan barang ke vendor dengan PPN 10% | Admin, Gudang | Terimplementasi |
| 4 | Penerimaan barang bertahap dengan validasi sisa | Admin, Gudang | Terimplementasi |
| 5 | Penjualan draft dan finalisasi dengan stored procedure | Admin, Kasir | Terimplementasi |
| 6 | Kartu stok dan riwayat mutasi | Semua | Terimplementasi |
| 7 | Dashboard ringkasan aktivitas | Semua | Terimplementasi |

### Alur Bisnis

1. **Barang masuk:** buat pengadaan (status `diproses`), tambah detail (harga diambil dari barang, lalu subtotal, PPN 10 persen, dan total dihitung ulang), lakukan penerimaan bertahap (tiap item tidak boleh melebihi sisa), kartu stok `masuk` bertambah, dan bila semua sisa 0 status pengadaan menjadi `selesai`.
2. **Barang keluar:** buat penjualan `draft` dengan margin aktif, tambah detail (cek stok, `harga_jual = harga + harga x persen / 100` dengan bilangan bulat), lalu finalisasi lewat stored procedure `sp_finalisasi_penjualan` yang menulis kartu stok `keluar` dan mengubah status menjadi `final`.
3. **Kartu stok:** menyimpan saldo setelah setiap mutasi. Saldo terakhir barang diambil dari view `v_stok_barang`.

### Aturan Bisnis

| No | Aturan | Status |
|---|---|---|
| 1 | Jumlah, harga, dan persen tidak boleh negatif, jumlah item harus lebih dari nol. | Terimplementasi |
| 2 | Barang, vendor, dan satuan non-aktif tidak boleh dipakai pada transaksi baru. | Terimplementasi |
| 3 | Penerimaan ditolak jika jumlah terima melebihi sisa atau pengadaan sudah selesai. | Terimplementasi |
| 4 | Saldo kartu stok tidak boleh negatif, baris barang dikunci saat mutasi. | Terimplementasi |
| 5 | Finalisasi hanya untuk penjualan draft dan hanya oleh pembuat atau admin. | Terimplementasi |
| 6 | Satuan tidak boleh dinonaktifkan jika masih dipakai barang aktif. | Terimplementasi |
| 7 | Password minimal 8 karakter dan hash tidak pernah muncul di response. | Terimplementasi |
| 8 | Semua uang menggunakan int64 rupiah tanpa pecahan. | Terimplementasi |

## Rancangan Database

Rancangan database menggunakan lima belas tabel, satu view, dan satu stored procedure. Seluruh nilai uang disimpan sebagai `BIGINT` rupiah tanpa desimal. Skema inti ada di `migrations/001_init.sql`; tabel autentikasi `role_permissions` dan `refresh_tokens` ditambahkan oleh `migrations/002_auth_rbac.sql`.

| No | Tabel | Fungsi | Kolom Utama dan Relasi |
|---|---|---|---|
| 1 | roles | Daftar role. | id, name. Satu role dipakai banyak user. |
| 2 | users | Akun pengguna. | id, role_id, username, email, password_hash, is_active. FK ke roles. |
| 3 | satuan | Satuan barang. | id, nama_satuan, is_active. Dipakai barang. |
| 4 | barang | Data master barang. | id, kode, nama, satuan_id, harga, is_active. FK ke satuan. |
| 5 | vendor | Pemasok barang. | id, nama, alamat, telepon, is_active. |
| 6 | margin_penjualan | Persentase margin. | id, persen, is_active, created_by. Hanya satu baris aktif. |
| 7 | pengadaan | Header pesanan. | id, vendor_id, user_id, status, subtotal, ppn, total. |
| 8 | detail_pengadaan | Rincian pesanan. | id, pengadaan_id, barang_id, jumlah, harga, subtotal. |
| 9 | penerimaan | Header penerimaan. | id, pengadaan_id, user_id, tanggal. |
| 10 | detail_penerimaan | Rincian barang diterima. | id, penerimaan_id, barang_id, jumlah_terima, harga. |
| 11 | penjualan | Header penjualan. | id, user_id, margin_id, status, total. |
| 12 | detail_penjualan | Rincian barang dijual. | id, penjualan_id, barang_id, jumlah, harga_jual, subtotal. |
| 13 | kartu_stok | Mutasi stok masuk dan keluar. | id, barang_id, jenis, jumlah, saldo, ref_tipe, ref_id. |
| 14 | role_permissions | Pemetaan permission ke role. | role_id, permission_name; kunci gabungan. |
| 15 | refresh_tokens | Refresh token aktif dan riwayat pencabutan. | id, user_id, token_hash (64 hex), expires_at, revoked_at, created_at. |

```mermaid
erDiagram
    roles ||--o{ users : has
    users ||--o{ pengadaan : membuat
    users ||--o{ penerimaan : mencatat
    users ||--o{ penjualan : kasir
    users ||--o{ margin_penjualan : created_by
    satuan ||--o{ barang : satuan
    vendor ||--o{ pengadaan : memasok
    pengadaan ||--o{ detail_pengadaan : berisi
    barang ||--o{ detail_pengadaan : dipesan
    pengadaan ||--o{ penerimaan : diterima
    penerimaan ||--o{ detail_penerimaan : berisi
    barang ||--o{ detail_penerimaan : diterima
    margin_penjualan ||--o{ penjualan : dipakai
    penjualan ||--o{ detail_penjualan : berisi
    barang ||--o{ detail_penjualan : dijual
    barang ||--o{ kartu_stok : mutasi

    roles {
        int id PK
        string name
    }
    users {
        int id PK
        int role_id FK
        string username
        string email
        string password_hash
        bool is_active
        timestamptz created_at
    }
    satuan {
        int id PK
        string nama_satuan
        bool is_active
    }
    barang {
        int id PK
        string kode
        string nama
        int satuan_id FK
        bigint harga
        bool is_active
        timestamptz created_at
    }
    vendor {
        int id PK
        string nama
        text alamat
        string telepon
        bool is_active
        timestamptz created_at
    }
    margin_penjualan {
        int id PK
        int persen
        bool is_active
        int created_by FK
        timestamptz created_at
    }
    pengadaan {
        int id PK
        int vendor_id FK
        int user_id FK
        timestamptz tanggal
        string status
        bigint subtotal
        bigint ppn
        bigint total
    }
    detail_pengadaan {
        int id PK
        int pengadaan_id FK
        int barang_id FK
        int jumlah
        bigint harga
        bigint subtotal
    }
    penerimaan {
        int id PK
        int pengadaan_id FK
        int user_id FK
        timestamptz tanggal
    }
    detail_penerimaan {
        int id PK
        int penerimaan_id FK
        int barang_id FK
        int jumlah_terima
        bigint harga
    }
    penjualan {
        int id PK
        int user_id FK
        int margin_id FK
        timestamptz tanggal
        string status
        bigint total
    }
    detail_penjualan {
        int id PK
        int penjualan_id FK
        int barang_id FK
        int jumlah
        bigint harga_jual
        bigint subtotal
    }
    kartu_stok {
        int id PK
        int barang_id FK
        string jenis
        int jumlah
        int saldo
        string ref_tipe
        int ref_id
        timestamptz created_at
    }
```

Catatan:

1. Harga pada `detail_pengadaan` adalah snapshot harga barang saat pesanan dibuat, sehingga perubahan harga master tidak mengubah nilai pesanan lama.
2. Hanya satu margin yang boleh aktif. Aturan ini dibuat dengan partial unique index pada kolom `is_active`.
3. Saldo pada `kartu_stok` adalah saldo setelah mutasi. Saldo terakhir sebuah barang diambil dari baris dengan id terbesar melalui view `v_stok_barang`.
4. Stored procedure `sp_finalisasi_penjualan` mengunci baris penjualan dan barang, memeriksa stok, lalu menulis kartu stok keluar dalam satu transaksi.
5. Penghapusan data master memakai soft delete `is_active`, bukan DELETE fisik, agar riwayat transaksi tetap utuh.
6. `kartu_stok` memakai referensi polimorfik `ref_tipe` dan `ref_id` ke penerimaan atau penjualan, sengaja tanpa foreign key.

## Arsitektur

Struktur proyek meliputi route, middleware, service, repository, model, helper, config, dan database, mengikuti Clean Architecture pada modul praktikum. Arah dependensi satu arah: route memanggil service, service memanggil repository, dan repository berbicara ke PostgreSQL. Model dipakai bersama sebagai bentuk data, sedangkan helper menyediakan fungsi response dan pembacaan request.
| Layer | Boleh mengimpor (proyek) | Larangan utama |
|---|---|---|
| app/model | Tidak ada | Query, logika bisnis, Fiber. |
| app/repository | app/model | Fiber, status HTTP, aturan bisnis. |
| app/service | app/model, app/repository, helper | SQL dan pgx, Fiber hanya untuk membaca request. |
| helper | app/model | Business logic dan query. |
| middleware | helper | Validasi bisnis dan query. |
| route | app/service, middleware, helper | If validasi dan logika bisnis. |
| config | app/service, route, middleware, helper | Logika bisnis. |
| database | config | Aturan bisnis. |

Struktur folder:

```text
Stokku/
|-- app/
|   |-- model/          # DTO dan bentuk data bersama
|   |-- repository/     # akses PostgreSQL (pgx)
|   `-- service/        # use case + aturan bisnis + unit test
|-- config/             # env, Fiber app, logger, CORS
|-- database/           # koneksi pgxpool
|-- helper/             # response, request, JWT, password, authz, context
|-- middleware/         # auth, permission, rate limit, logger, CORS
|-- migrations/
|   |-- 001_init.sql
|   `-- 002_auth_rbac.sql
|-- route/              # pemetaan endpoint + penjaga
|-- scripts/e2e.sh      # uji API end-to-end dengan curl
|-- docs/
|   `-- requests.http
|-- main.go
|-- go.mod
|-- .env.example
`-- README.md
```

## Endpoint

Seluruh endpoint memakai prefix `/api/v1`.

| Modul | Endpoint | Akses |
|---|---|---|
| Health | `GET /health` | Publik |
| Auth | `POST /auth/login`, `POST /auth/refresh`, `POST /auth/logout`, `GET /auth/me` | Publik, kecuali `me` butuh Bearer |
| User | `GET/POST /users`, `GET/PUT/PATCH/DELETE /users/:id`, `PATCH /users/:id/role` | Admin; pemilik untuk GET/PUT/PATCH dirinya |
| Role | CRUD `/roles` | Admin |
| Data master | CRUD `/satuan`, `/barang`, `/vendor`; `/margin` dan aktivasi | Baca semua role, tulis Admin |
| Pengadaan | List, detail, buat, tambah/hapus item, hapus | Admin, Gudang |
| Penerimaan | List, detail, buat | Admin, Gudang |
| Penjualan | List, detail, buat, tambah/hapus detail, finalisasi, hapus | Admin, Kasir; pemilik atau `penjualan:update:any` |
| Kartu stok | `GET /kartu-stok`, `GET /kartu-stok/:barang_id` | Semua role |
| Dashboard | `GET /dashboard` | Semua role |

### Format Response dan Status

```json
{
  "success": true,
  "message": "ok",
  "data": {},
  "meta": { "page": 1, "limit": 10, "total": 0, "total_pages": 0 }
}
```

```json
{
  "success": false,
  "message": "validasi gagal",
  "errors": { "nama_satuan": "wajib diisi" }
}
```

| Status | Makna |
|---|---|
| 200 | Sukses membaca atau mengubah. |
| 201 | Data baru dibuat, header Location disertakan. |
| 204 | Data berhasil dinonaktifkan, tanpa body. |
| 400 | JSON rusak atau id bukan angka positif. |
| 401 | Belum login atau token tidak valid/kedaluwarsa. |
| 403 | Tidak berhak atau akun nonaktif. |
| 404 | Data atau endpoint tidak ditemukan. |
| 409 | Duplikat nilai unik. |
| 413 | Body melebihi 1 MB. |
| 415 | Content-Type bukan application/json. |
| 422 | Validasi field atau aturan bisnis gagal. |
| 429 | Rate limit login. |
| 500 | Kesalahan server, detail hanya di log. |

## Teknologi

Go, Fiber v2, PostgreSQL dengan pgx/v5 (pgxpool), JWT HS256 (`golang-jwt/jwt/v5`), bcrypt, godotenv, `log/slog` (JSON) dengan lumberjack untuk rotasi log. Middleware: request id, recover, helmet, CORS, request logger, autentikasi Bearer, permission RBAC, validasi Content-Type, dan rate limit login.

## Cara Menjalankan

Prasyarat: Go (sesuai versi pada `go.mod`) dan PostgreSQL.

```bash
git clone https://github.com/putriamdw/Stokku.git
cd Stokku
cp .env.example .env
createdb stokku
psql "$DATABASE_URL" -f migrations/001_init.sql
psql "$DATABASE_URL" -f migrations/002_auth_rbac.sql
go mod tidy
go run .
```

Isi `.env` dari `.env.example`, minimal `DATABASE_URL`, `JWT_SECRET` (gunakan `openssl rand -hex 32`), dan `ADMIN_*`. Saat server pertama kali berjalan, akun admin dibuat otomatis bila belum ada. Server berjalan di `http://localhost:3000`; cek dengan `GET /api/v1/health` lalu login memakai akun admin.

| Variabel | Keterangan |
|---|---|
| DATABASE_URL | Wajib, koneksi PostgreSQL. |
| APP_NAME, APP_PORT | Nama aplikasi dan port (bawaan 3000). |
| LOG_LEVEL | Opsional, bawaan `info`. |
| JWT_SECRET | Wajib, minimal 32 karakter; dipakai menandatangani access token. |
| JWT_ISSUER | Opsional, bawaan `stokku`. |
| JWT_ACCESS_TTL_MINUTES | Opsional, bawaan 15 menit. |
| JWT_REFRESH_TTL_DAYS | Opsional, bawaan 7 hari. |
| ALLOWED_ORIGINS | Opsional, daftar origin CORS dipisah koma. |
| ADMIN_USERNAME, ADMIN_EMAIL, ADMIN_PASSWORD | Seed akun admin saat server pertama kali berjalan. |

Berkas `.env` asli tidak boleh di-commit. Log ditulis ke stdout dan `logs/app.log`. Saat menerima SIGINT atau SIGTERM, server memberi waktu sepuluh detik agar request yang berjalan selesai sebelum ditutup.

## Pengujian

```bash
go build ./...
go vet ./...
go test ./...
```

Unit test mencakup aturan validasi, keamanan password, JWT, permission set, authz, dan aturan bisnis transaksi. Uji API end-to-end tersedia di `scripts/e2e.sh` (curl):

```bash
# server harus berjalan dan database sudah dimigrasi + admin ter-seed
ADMIN_PASS="$(grep '^ADMIN_PASSWORD=' .env | cut -d= -f2-)" bash scripts/e2e.sh
```

Hasil eksekusi terakhir: 115 pemeriksaan otomatis lulus, A9 (token kedaluwarsa) lulus secara manual, dan 80 request Insomnia lulus.

## Anggota dan Peran

| No | Nama | NIM | Peran | Fokus Pekerjaan |
|---|---|---|---|---|
| 1 | Putri Atika Mahardika D | 434241080 | Git Master | Commit awal, migrasi, database, model, repository, review dan merge. |
| 2 | Diaul Haq | 434241074 | Anggota | Config, helper, middleware, service, rules dan test, route, dokumentasi. |

## Alur Kerja Git

Setiap anggota bekerja di branch sendiri dengan micro commit (Conventional Commits), lalu membuat pull request ke `main`. Hanya Git Master yang melakukan merge, dengan opsi Create a merge commit agar commit setiap anggota tetap terlihat. Pembagian branch dan commit lengkap ada pada laporan (Bab V).

## Batasan Saat Ini

- Rate limit login disimpan di memori proses, sehingga tiap instance memiliki hitungan sendiri.
- Belum ada endpoint untuk mencabut semua sesi user secara manual; pencabutan massal terjadi saat password diubah atau akun dinonaktifkan.
- Belum ada frontend; API diuji lewat curl, REST Client, dan Insomnia.
- Penghapusan data master memakai soft delete, sehingga data historis tetap tersimpan.