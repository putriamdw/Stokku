-- 002_auth_rbac.sql : Autentikasi (Modul 5) + RBAC (Modul 6) untuk Stokku
-- Prasyarat: 001_init.sql sudah dijalankan (tabel roles & users sudah ada).
-- Skrip ini AMAN dijalankan berulang (idempotent).
-- Catatan untuk agent: cocokkan nama tabel/kolom dengan 001_init.sql di repo
-- (roles.id/roles.name, users.role_id). Jangan mengubah struktur tabel lama
-- kecuali yang tertulis di sini.

-- ---------------------------------------------------------------
-- 1. refresh_tokens (Modul 5, Langkah 1)
--    Yang disimpan adalah HASH token, bukan token aslinya.
-- ---------------------------------------------------------------
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id         BIGSERIAL PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS refresh_tokens_user_id_idx ON refresh_tokens (user_id);

-- ---------------------------------------------------------------
-- 2. Username unik tanpa membedakan huruf besar/kecil
--    (login memakai LOWER(username) = LOWER($1), Modul 5)
-- ---------------------------------------------------------------
CREATE UNIQUE INDEX IF NOT EXISTS users_username_lower_idx ON users (LOWER(username));

-- ---------------------------------------------------------------
-- 3. Nama role selalu huruf kecil (aturan role, lihat docs/RBAC_SPEC.md)
-- ---------------------------------------------------------------
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'roles_name_lowercase') THEN
        ALTER TABLE roles ADD CONSTRAINT roles_name_lowercase CHECK (name = LOWER(name));
    END IF;
END $$;

-- ---------------------------------------------------------------
-- 4. permissions (Modul 6, Langkah 1) - pola domain:action:scope
-- ---------------------------------------------------------------
CREATE TABLE IF NOT EXISTS permissions (
    name        VARCHAR(50) PRIMARY KEY,
    description VARCHAR(150) NOT NULL
);

INSERT INTO permissions (name, description) VALUES
    ('user:list',            'Melihat daftar seluruh user'),
    ('user:read:any',        'Melihat data user mana pun'),
    ('user:create',          'Membuat user baru'),
    ('user:update:any',      'Mengubah data user mana pun (termasuk is_active)'),
    ('user:delete',          'Menonaktifkan user'),
    ('role:assign',          'Mengubah role milik user lain'),
    ('role:manage',          'Mengelola data role (CRUD)'),
    ('master:read',          'Melihat data master: satuan, barang, vendor, margin'),
    ('master:write',         'Mengubah data master: satuan, barang, vendor, margin'),
    ('pengadaan:read',       'Melihat pengadaan'),
    ('pengadaan:write',      'Membuat dan mengubah pengadaan'),
    ('penerimaan:read',      'Melihat penerimaan'),
    ('penerimaan:write',     'Mencatat penerimaan barang'),
    ('penjualan:read',       'Melihat penjualan'),
    ('penjualan:write',      'Membuat penjualan dan mengelola penjualan miliknya'),
    ('penjualan:update:any', 'Mengelola penjualan milik kasir mana pun'),
    ('kartu_stok:read',      'Melihat kartu stok'),
    ('dashboard:read',       'Melihat dashboard')
ON CONFLICT (name) DO NOTHING;

-- ---------------------------------------------------------------
-- 5. role_permissions - inti model RBAC
--    Kunci ke roles.id (struktur roles Stokku memakai id, bukan name)
-- ---------------------------------------------------------------
CREATE TABLE IF NOT EXISTS role_permissions (
    role_id         INT NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_name VARCHAR(50) NOT NULL REFERENCES permissions(name) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_name)
);

-- admin: semua permission
INSERT INTO role_permissions (role_id, permission_name)
SELECT r.id, p.name FROM roles r CROSS JOIN permissions p WHERE r.name = 'admin'
ON CONFLICT DO NOTHING;

-- gudang & kasir
INSERT INTO role_permissions (role_id, permission_name)
SELECT r.id, v.permission_name
FROM (VALUES
    ('gudang', 'master:read'),
    ('gudang', 'pengadaan:read'),
    ('gudang', 'pengadaan:write'),
    ('gudang', 'penerimaan:read'),
    ('gudang', 'penerimaan:write'),
    ('gudang', 'kartu_stok:read'),
    ('gudang', 'dashboard:read'),
    ('kasir',  'master:read'),
    ('kasir',  'penjualan:read'),
    ('kasir',  'penjualan:write'),
    ('kasir',  'kartu_stok:read'),
    ('kasir',  'dashboard:read')
) AS v(role_name, permission_name)
JOIN roles r ON r.name = v.role_name
ON CONFLICT DO NOTHING;
