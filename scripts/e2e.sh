#!/usr/bin/env bash
# Uji endpoint Stokku dari awal sampai akhir memakai curl.
# Jalankan server lebih dulu, lalu:
#   ADMIN_PASS="$(grep '^ADMIN_PASSWORD=' .env | cut -d= -f2-)" ./scripts/e2e.sh
# Password admin tidak disimpan di skrip; akun uji memakai TEST_PASS (bawaan Rahasia123).
set -uo pipefail

BASE_URL="${BASE_URL:-http://localhost:3000/api/v1}"
ADMIN_USER="${ADMIN_USER:-admin}"
ADMIN_PASS="${ADMIN_PASS:?ADMIN_PASS belum diisi; ambil ADMIN_PASSWORD dari .env}"
TEST_PASS="${TEST_PASS:-Rahasia123}"
DB_CONN="${DB_CONN:-stokku}"
RESULT_FILE="${RESULT_FILE:-/tmp/stokku-e2e.tsv}"

BODY=""
ACTUAL=""
PASSED=0
FAILED=0
: >"$RESULT_FILE"

record() {
	local id="$1" desc="$2" expected="$3" actual="$4" result="LULUS"
	if [ "$expected" != "$actual" ]; then
		result="GAGAL"
		FAILED=$((FAILED + 1))
	else
		PASSED=$((PASSED + 1))
	fi
	printf '%s\t%s\t%s\t%s\t%s\n' "$id" "$desc" "$expected" "$actual" "$result" >>"$RESULT_FILE"
	printf '[%s] %-6s %-55s harap=%-12s dapat=%s\n' "$result" "$id" "$desc" "$expected" "$actual"
}

call() {
	local method="$1" path="$2" token="${3:-}" body="${4:-}"
	local args=(-s -o /tmp/stokku-e2e-body.json -w '%{http_code}' -X "$method" "$BASE_URL$path")
	if [ -n "$token" ]; then args+=(-H "Authorization: Bearer $token"); fi
	if [ -n "$body" ]; then args+=(-H "Content-Type: application/json" --data "$body"); fi
	ACTUAL=$(curl "${args[@]}")
	BODY=$(cat /tmp/stokku-e2e-body.json 2>/dev/null || true)
}

jget() { printf '%s' "$BODY" | jq -r "$1" 2>/dev/null; }

login() {
	call POST /auth/login "" "{\"username\":\"$1\",\"password\":\"$2\"}"
}

login_ok() {
	login "$1" "$2" >/dev/null
	[ "$ACTUAL" = "200" ] && printf '%s' "$(jget '.data.access_token')"
}

# Reset hit rate limiter: login sukses menghapus catatan percobaan gagal.
reset_limiter() {
	for _ in 1 2 3 4 5; do login "$ADMIN_USER" "$ADMIN_PASS" >/dev/null; done
}

echo "== preflight =="
curl -sf "$BASE_URL/health" >/dev/null || {
	echo "server tidak berjalan di $BASE_URL"
	exit 1
}

echo "== autentikasi =="
login "$ADMIN_USER" "$ADMIN_PASS"
ADMIN_TOKEN=$(jget '.data.access_token')
ADMIN_REFRESH=$(jget '.data.refresh_token')
record A1 "login admin benar" "200/true/Bearer/900" \
	"$ACTUAL/$(jget '.success')/$(jget '.data.token_type')/$(jget '.data.expires_in')"

login "$ADMIN_USER" "salahsekali9"
record A2 "login password salah" "401/username atau password salah" "$ACTUAL/$(jget '.message')"

reset_limiter
login "tidakada" "salahsekali9"
record A3 "login username tidak ada (pesan sama)" "401/username atau password salah" "$ACTUAL/$(jget '.message')"

reset_limiter
call GET /auth/me "$ADMIN_TOKEN"
ME_PASSWORD_LEAK=$(printf '%s' "$BODY" | jq '[.. | objects | select(has("password") or has("password_hash"))] | length')
record A4 "respons me tanpa password" "0" "$ME_PASSWORD_LEAK"

call GET /users "$ADMIN_TOKEN"
USERS_PASSWORD_LEAK=$(printf '%s' "$BODY" | jq '[.. | objects | select(has("password") or has("password_hash"))] | length')
record A4b "respons daftar user tanpa password" "0" "$USERS_PASSWORD_LEAK"

NOAUTH_HEADER=$(curl -s -D - -o /dev/null "$BASE_URL/auth/me" | tr -d '\r' | awk -F': ' 'tolower($1)=="www-authenticate"{print $2}')
NOAUTH_STATUS=$(curl -s -o /dev/null -w '%{http_code}' "$BASE_URL/auth/me")
record A5 "me tanpa token" "401/Bearer realm=\"api\"" "$NOAUTH_STATUS/$NOAUTH_HEADER"

call GET /auth/me "$ADMIN_TOKEN"
ADMIN_ID=$(jget '.data.user.id')
record A6 "me dengan token sah" "200/true/admin" \
	"$ACTUAL/$(jget '.success')/$(jget '.data.user.role')"

call GET /auth/me "${ADMIN_TOKEN}x"
record A7 "token diubah satu karakter" "401/access token tidak valid" "$ACTUAL/$(jget '.message')"

ALG_NONE="eyJhbGciOiJub25lIiwidHlwIjoiSldUIn0.eyJ1c2VybmFtZSI6ImFkbWluIiwicm9sZSI6ImFkbWluIiwic3ViIjoiMSJ9."
call GET /users "$ALG_NONE"
record A8 "token alg:none ditolak" "401" "$ACTUAL"

call POST /auth/refresh "" "{\"refresh_token\":\"$ADMIN_REFRESH\"}"
NEW_REFRESH=$(jget '.data.refresh_token')
NEW_ACCESS=$(jget '.data.access_token')
record A10 "refresh token sah (rotasi)" "200/true" "$ACTUAL/$(jget '.success')"
ADMIN_TOKEN="$NEW_ACCESS"

call POST /auth/refresh "" "{\"refresh_token\":\"$ADMIN_REFRESH\"}"
record A11 "refresh token lama dipakai lagi" "401" "$ACTUAL"

echo "== role & user =="
call GET /roles "$ADMIN_TOKEN"
ADMIN_ROLE_ID=$(printf '%s' "$BODY" | jq -r '.data[] | select(.name=="admin") | .id')
record R12 "admin lihat daftar role" "200" "$ACTUAL"

call POST /roles "$ADMIN_TOKEN" '{"name":"auditor"}'
AUDITOR_ROLE_ID=$(jget '.data.id')
record R13a "admin buat role auditor" "201" "$ACTUAL"
call DELETE "/roles/$AUDITOR_ROLE_ID" "$ADMIN_TOKEN"
record R13b "admin hapus role tak terpakai" "204" "$ACTUAL"
call DELETE "/roles/$ADMIN_ROLE_ID" "$ADMIN_TOKEN"
record R13c "role admin tidak boleh dihapus" "422" "$ACTUAL"

call POST /users "$ADMIN_TOKEN" "{\"username\":\"gudang1\",\"email\":\"gudang1@stokku.local\",\"password\":\"$TEST_PASS\",\"role\":\"gudang\"}"
GUDANG_ID=$(jget '.data.id')
record R2a "admin buat gudang1" "201" "$ACTUAL"

call POST /users "$ADMIN_TOKEN" "{\"username\":\"kasir1\",\"email\":\"kasir1@stokku.local\",\"password\":\"$TEST_PASS\",\"role\":\"kasir\"}"
KASIR1_ID=$(jget '.data.id')
record R2b "admin buat kasir1" "201" "$ACTUAL"

call POST /users "$ADMIN_TOKEN" "{\"username\":\"kasir2\",\"email\":\"kasir2@stokku.local\",\"password\":\"$TEST_PASS\",\"role\":\"kasir\"}"
KASIR2_ID=$(jget '.data.id')
record R2c "admin buat kasir2" "201" "$ACTUAL"

call POST /users "$ADMIN_TOKEN" "{\"username\":\"nonaktif1\",\"email\":\"nonaktif1@stokku.local\",\"password\":\"$TEST_PASS\",\"role\":\"kasir\"}"
NONAKTIF_ID=$(jget '.data.id')
record R2d "admin buat nonaktif1" "201" "$ACTUAL"

call POST /users "$ADMIN_TOKEN" "{\"username\":\"KASIR1\",\"email\":\"lain@stokku.local\",\"password\":\"$TEST_PASS\",\"role\":\"kasir\"}"
record "R2e" "username ganda beda kapital" "409" "$ACTUAL"

call POST /users "$ADMIN_TOKEN" '{"username":"lemah1","email":"lemah1@stokku.local","password":"password1","role":"kasir"}'
record "R2f" "password lemah ditolak" "422" "$ACTUAL"

call GET /users "$ADMIN_TOKEN"
record R1a "admin lihat daftar user" "200" "$ACTUAL"

call PATCH "/users/$NONAKTIF_ID" "$ADMIN_TOKEN" '{"is_active":false}'
record A13b "admin menonaktifkan nonaktif1" "200" "$ACTUAL"
login "nonaktif1" "$TEST_PASS"
record A13c "login akun nonaktif" "403/akun dinonaktifkan" "$ACTUAL/$(jget '.message')"
reset_limiter

call PATCH "/users/$ADMIN_ID/role" "$ADMIN_TOKEN" '{"role":"kasir"}'
record R10 "admin ubah role diri sendiri" "422" "$ACTUAL"
call PATCH "/users/$KASIR2_ID/role" "$ADMIN_TOKEN" '{"role":"direktur"}'
record R11 "assign role tidak dikenal" "422" "$ACTUAL"
call DELETE "/users/$ADMIN_ID" "$ADMIN_TOKEN"
record R8 "admin hapus dirinya sendiri" "403" "$ACTUAL"

call PATCH "/users/$KASIR2_ID/role" "$ADMIN_TOKEN" '{"role":"gudang"}'
record R9a "admin ubah role kasir2 ke gudang" "200" "$ACTUAL"
call PATCH "/users/$KASIR2_ID/role" "$ADMIN_TOKEN" '{"role":"kasir"}'
record R9b "admin kembalikan role kasir2" "200" "$ACTUAL"

GUDANG_TOKEN=$(login_ok gudang1 "$TEST_PASS")
KASIR1_TOKEN=$(login_ok kasir1 "$TEST_PASS")
KASIR2_TOKEN=$(login_ok kasir2 "$TEST_PASS")
record "LOGIN-ROLE" "login gudang1/kasir1/kasir2" "token" \
	"$([ -n "$GUDANG_TOKEN" ] && [ -n "$KASIR1_TOKEN" ] && [ -n "$KASIR2_TOKEN" ] && echo token || echo kosong)"

echo "== matriks RBAC =="
call GET /users "$GUDANG_TOKEN"
record R1b "gudang lihat daftar user" "403" "$ACTUAL"
call GET /users "$KASIR1_TOKEN"
record R1c "kasir lihat daftar user" "403" "$ACTUAL"

call GET "/users/$KASIR1_ID" "$KASIR1_TOKEN"
record R3 "kasir1 lihat dirinya sendiri" "200" "$ACTUAL"
call GET "/users/$KASIR2_ID" "$KASIR1_TOKEN"
record R4 "kasir1 lihat user lain" "403" "$ACTUAL"
call PUT "/users/$KASIR2_ID" "$KASIR1_TOKEN" '{"username":"kasir2","email":"ganti@stokku.local"}'
record R5 "kasir1 ubah user lain" "403" "$ACTUAL"
call PATCH "/users/$KASIR1_ID" "$KASIR1_TOKEN" '{"is_active":false}'
record R6 "kasir1 nonaktifkan dirinya" "403" "$ACTUAL"
call PATCH "/users/$KASIR1_ID" "$KASIR1_TOKEN" '{"email":"kasir1@stokku.local","role":"admin"}'
record A16 "sisipkan role admin di PATCH diri" "200/kasir" "$ACTUAL/$(jget '.data.role')"
call GET /roles "$KASIR1_TOKEN"
record R12b "kasir lihat daftar role" "403" "$ACTUAL"

call GET /barang "$ADMIN_TOKEN"
record R14a "admin lihat barang" "200" "$ACTUAL"
call GET /barang "$GUDANG_TOKEN"
record R14b "gudang lihat barang" "200" "$ACTUAL"
call GET /barang "$KASIR1_TOKEN"
record R14c "kasir lihat barang" "200" "$ACTUAL"
call GET /margin/aktif "$KASIR1_TOKEN"
record R14d "kasir lihat margin aktif (belum ada = 404)" "404" "$ACTUAL"

call POST /satuan "$KASIR1_TOKEN" '{"nama_satuan":"dus"}'
record R15a "kasir buat satuan" "403" "$ACTUAL"
call POST /barang "$GUDANG_TOKEN" '{"kode":"X-1","nama":"X","satuan_id":1,"harga":1000}'
record R15b "gudang buat barang" "403" "$ACTUAL"
call POST /vendor "$KASIR1_TOKEN" '{"nama":"Vendor Kasir"}'
record R15c "kasir buat vendor" "403" "$ACTUAL"
call POST /margin "$KASIR1_TOKEN" '{"persen":5}'
record R15d "kasir buat margin" "403" "$ACTUAL"

call GET /pengadaan "$KASIR1_TOKEN"
record R18a "kasir lihat pengadaan" "403" "$ACTUAL"
call GET /penerimaan "$KASIR1_TOKEN"
record R20a "kasir lihat penerimaan" "403" "$ACTUAL"
call POST /penjualan "$GUDANG_TOKEN" '{}'
record R21 "gudang buat penjualan" "403" "$ACTUAL"
call GET /penjualan "$GUDANG_TOKEN"
record R22 "gudang lihat penjualan" "403" "$ACTUAL"
call GET /dashboard "$KASIR1_TOKEN"
record R26a "kasir lihat dashboard" "200" "$ACTUAL"
call GET /kartu-stok "$GUDANG_TOKEN"
record R26b "gudang lihat kartu stok" "200" "$ACTUAL"

call POST /users "$ADMIN_TOKEN" "{\"username\":\"hapus1\",\"email\":\"hapus1@stokku.local\",\"password\":\"$TEST_PASS\",\"role\":\"kasir\"}"
HAPUS_ID=$(jget '.data.id')
call DELETE "/users/$HAPUS_ID" "$ADMIN_TOKEN"
record R7a "admin hapus user lain" "204" "$ACTUAL"
call DELETE "/users/$NONAKTIF_ID" "$GUDANG_TOKEN"
record R7b "gudang hapus user lain" "403" "$ACTUAL"
call DELETE "/users/$NONAKTIF_ID" "$KASIR1_TOKEN"
record R7c "kasir hapus user lain" "403" "$ACTUAL"
call POST /roles "$GUDANG_TOKEN" '{"name":"gudang-ekstra"}'
record R13d "gudang buat role" "403" "$ACTUAL"
call DELETE "/roles/$ADMIN_ROLE_ID" "$KASIR1_TOKEN"
record R13e "kasir hapus role" "403" "$ACTUAL"

for path in /users /barang /penjualan /dashboard; do
	call GET "$path" ""
	record "A20$path" "tanpa token $path" "401" "$ACTUAL"
done

echo "== alur bisnis E2E =="
call POST /satuan "$ADMIN_TOKEN" '{"nama_satuan":"pcs-uji"}'
SATUAN_ID=$(jget '.data.id')
record E1a "admin buat satuan" "201" "$ACTUAL"
call POST /barang "$ADMIN_TOKEN" "{\"kode\":\"BRG-UJI-1\",\"nama\":\"Barang Uji\",\"satuan_id\":$SATUAN_ID,\"harga\":10000}"
BARANG_ID=$(jget '.data.id')
record E1b "admin buat barang harga 10000" "201" "$ACTUAL"
call POST /vendor "$ADMIN_TOKEN" '{"nama":"Vendor Uji","alamat":"Surabaya","telepon":"081234567890"}'
VENDOR_ID=$(jget '.data.id')
record E1c "admin buat vendor" "201" "$ACTUAL"
call POST /margin "$ADMIN_TOKEN" '{"persen":20}'
MARGIN_ID=$(jget '.data.id')
record E1d "admin buat margin 20%" "201" "$ACTUAL"
call PUT "/margin/$MARGIN_ID/aktifkan" "$ADMIN_TOKEN"
record E1e "admin aktifkan margin" "200/20/true" "$ACTUAL/$(jget '.data.persen')/$(jget '.data.is_active')"
call GET /margin/aktif "$GUDANG_TOKEN"
record R14e "gudang lihat margin aktif" "200/20" "$ACTUAL/$(jget '.data.persen')"
call PUT "/margin/$MARGIN_ID/aktifkan" "$GUDANG_TOKEN"
record R16 "gudang aktifkan margin" "403" "$ACTUAL"
ACTIVE_MARGINS=$(psql "$DB_CONN" -Atc "SELECT COUNT(*) FROM margin_penjualan WHERE is_active")
record E1f "hanya satu margin aktif" "1" "$ACTIVE_MARGINS"

call POST /pengadaan "$GUDANG_TOKEN" "{\"vendor_id\":$VENDOR_ID}"
PENGADAAN_ID=$(jget '.data.id')
record E2 "gudang buat pengadaan" "201/diproses/$GUDANG_ID" \
	"$ACTUAL/$(jget '.data.status')/$(jget '.data.user_id')"
call POST /pengadaan "$KASIR1_TOKEN" "{\"vendor_id\":$VENDOR_ID}"
record R17a "kasir buat pengadaan" "403" "$ACTUAL"
call POST "/pengadaan/$PENGADAAN_ID/detail" "$KASIR1_TOKEN" "{\"barang_id\":$BARANG_ID,\"jumlah\":1}"
record R17b "kasir tambah detail pengadaan" "403" "$ACTUAL"
call GET /pengadaan/belum-selesai "$GUDANG_TOKEN"
record R18b "gudang lihat pengadaan belum selesai" "200" "$ACTUAL"

call POST "/pengadaan/$PENGADAAN_ID/detail" "$GUDANG_TOKEN" "{\"barang_id\":$BARANG_ID,\"jumlah\":50}"
record E3 "detail 50 (subtotal/ppn/total)" "201/500000/50000/550000" \
	"$ACTUAL/$(jget '.data.subtotal')/$(jget '.data.ppn')/$(jget '.data.total')"

call POST "/pengadaan/$PENGADAAN_ID/detail" "$GUDANG_TOKEN" "{\"barang_id\":$BARANG_ID,\"jumlah\":5}"
record E4 "barang yang sama lagi" "409" "$ACTUAL"

call POST /penerimaan "$KASIR1_TOKEN" "{\"pengadaan_id\":$PENGADAAN_ID,\"items\":[{\"barang_id\":$BARANG_ID,\"jumlah_terima\":1}]}"
record R19 "kasir buat penerimaan" "403" "$ACTUAL"
call POST /penerimaan "$GUDANG_TOKEN" "{\"pengadaan_id\":$PENGADAAN_ID,\"items\":[{\"barang_id\":$BARANG_ID,\"jumlah_terima\":30}]}"
record E5 "penerimaan parsial 30" "201" "$ACTUAL"
call GET /penerimaan "$GUDANG_TOKEN"
record R20b "gudang lihat penerimaan" "200" "$ACTUAL"
call GET "/pengadaan/$PENGADAAN_ID" "$GUDANG_TOKEN"
record E5b "pengadaan tetap diproses" "diproses" "$(jget '.data.status')"

call POST /penerimaan "$GUDANG_TOKEN" "{\"pengadaan_id\":$PENGADAAN_ID,\"items\":[{\"barang_id\":$BARANG_ID,\"jumlah_terima\":30}]}"
record E6 "penerimaan melebihi sisa" "422" "$ACTUAL"
call POST /penerimaan "$GUDANG_TOKEN" "{\"pengadaan_id\":$PENGADAAN_ID,\"items\":[{\"barang_id\":$BARANG_ID,\"jumlah_terima\":20}]}"
record E7 "penerimaan sisa 20" "201" "$ACTUAL"
call GET "/pengadaan/$PENGADAAN_ID" "$GUDANG_TOKEN"
record E7b "pengadaan otomatis selesai" "selesai" "$(jget '.data.status')"
call DELETE "/pengadaan/$PENGADAAN_ID" "$GUDANG_TOKEN"
record E8 "hapus pengadaan yang sudah diterima" "422" "$ACTUAL"

call POST /penjualan "$KASIR1_TOKEN" '{}'
PENJUALAN_ID=$(jget '.data.id')
record E9 "kasir1 buat penjualan" "201/draft/$KASIR1_ID" \
	"$ACTUAL/$(jget '.data.status')/$(jget '.data.user_id')"
call POST "/penjualan/$PENJUALAN_ID/detail" "$KASIR1_TOKEN" "{\"barang_id\":$BARANG_ID,\"jumlah\":100}"
record E10 "detail melebihi stok" "422" "$ACTUAL"
call POST "/penjualan/$PENJUALAN_ID/detail" "$KASIR1_TOKEN" "{\"barang_id\":$BARANG_ID,\"jumlah\":10}"
record E11 "detail 10, harga_jual 12000" "201/12000" "$ACTUAL/$(jget '.data.items[0].harga_jual')"

call POST "/penjualan/$PENJUALAN_ID/detail" "$KASIR2_TOKEN" "{\"barang_id\":$BARANG_ID,\"jumlah\":1}"
record R23 "kasir2 tambah detail penjualan kasir1" "403" "$ACTUAL"

call POST /penjualan "$KASIR1_TOKEN" '{}'
SALE_OWN_ID=$(jget '.data.id')
call POST "/penjualan/$SALE_OWN_ID/detail" "$ADMIN_TOKEN" "{\"barang_id\":$BARANG_ID,\"jumlah\":1}"
record R23admin "admin tambah detail penjualan kasir1" "201" "$ACTUAL"
call POST "/penjualan/$SALE_OWN_ID/detail" "$GUDANG_TOKEN" "{\"barang_id\":$BARANG_ID,\"jumlah\":1}"
record R23gudang "gudang tambah detail penjualan kasir1" "403" "$ACTUAL"
call POST "/penjualan/$SALE_OWN_ID/finalisasi" "$GUDANG_TOKEN"
record R24gudang "gudang finalisasi penjualan kasir1" "403" "$ACTUAL"
call DELETE "/penjualan/$SALE_OWN_ID" "$GUDANG_TOKEN"
record R25gudang "gudang hapus penjualan kasir1" "403" "$ACTUAL"
call DELETE "/penjualan/$SALE_OWN_ID" "$ADMIN_TOKEN"
record R25admin2 "admin hapus draft penjualan kasir1" "204" "$ACTUAL"
call POST "/penjualan/$PENJUALAN_ID/finalisasi" "$KASIR2_TOKEN"
record E12 "kasir2 finalisasi penjualan kasir1" "403" "$ACTUAL"
call DELETE "/penjualan/$PENJUALAN_ID" "$KASIR2_TOKEN"
record R25b "kasir2 hapus penjualan kasir1" "403" "$ACTUAL"
call POST "/penjualan/$PENJUALAN_ID/finalisasi" "$KASIR1_TOKEN"
record E13 "kasir1 finalisasi" "200/final" "$ACTUAL/$(jget '.data.status')"
call POST "/penjualan/$PENJUALAN_ID/detail" "$KASIR1_TOKEN" "{\"barang_id\":$BARANG_ID,\"jumlah\":1}"
record E14 "tambah detail setelah final" "422" "$ACTUAL"

call GET "/kartu-stok/$BARANG_ID" "$KASIR1_TOKEN"
STOK_AKHIR=$(jget '.data.stok')
MUTASI=$(printf '%s' "$BODY" | jq '.data.riwayat | length')
MUTASI_TERAKHIR=$(jget '.data.riwayat[0].jenis')
SALDO_TERAKHIR=$(jget '.data.riwayat[0].saldo')
record E15 "kartu stok 3 mutasi, saldo 40" "40/3/keluar/40" \
	"$STOK_AKHIR/$MUTASI/$MUTASI_TERAKHIR/$SALDO_TERAKHIR"
call GET "/kartu-stok/$BARANG_ID" "$GUDANG_TOKEN"
record R26c "gudang lihat kartu stok barang" "200" "$ACTUAL"

call POST /penjualan "$KASIR1_TOKEN" '{}'
SALE_ADMIN_ID=$(jget '.data.id')
call POST "/penjualan/$SALE_ADMIN_ID/detail" "$KASIR1_TOKEN" "{\"barang_id\":$BARANG_ID,\"jumlah\":1}"
record R24a "siapkan draft kasir1 untuk admin" "201" "$ACTUAL"
call POST "/penjualan/$SALE_ADMIN_ID/finalisasi" "$ADMIN_TOKEN"
record R24b "admin finalisasi penjualan kasir1" "200/final" "$ACTUAL/$(jget '.data.status')"

call POST /penjualan "$KASIR1_TOKEN" '{}'
SALE_DELETE_ID=$(jget '.data.id')
call DELETE "/penjualan/$SALE_DELETE_ID" "$ADMIN_TOKEN"
record R25a "admin hapus draft milik kasir1" "204" "$ACTUAL"

call POST /penjualan "$ADMIN_TOKEN" '{}'
SALE_EMPTY_ID=$(jget '.data.id')
call POST "/penjualan/$SALE_EMPTY_ID/finalisasi" "$ADMIN_TOKEN"
record E17 "finalisasi penjualan tanpa detail" "422" "$ACTUAL"
call DELETE "/penjualan/$SALE_EMPTY_ID" "$ADMIN_TOKEN"

call GET /dashboard "$GUDANG_TOKEN"
record E16 "dashboard gudang" "200/true" "$ACTUAL/$(jget '.success')"

DB_PENGADAAN_USER=$(psql "$DB_CONN" -Atc "SELECT user_id FROM pengadaan WHERE id=$PENGADAAN_ID")
DB_PENJUALAN_USER=$(psql "$DB_CONN" -Atc "SELECT user_id FROM penjualan WHERE id=$PENJUALAN_ID")
DB_MARGIN_USER=$(psql "$DB_CONN" -Atc "SELECT created_by FROM margin_penjualan WHERE id=$MARGIN_ID")
record E18 "identitas transaksi dari token" "$GUDANG_ID/$KASIR1_ID/$ADMIN_ID" \
	"$DB_PENGADAAN_USER/$DB_PENJUALAN_USER/$DB_MARGIN_USER"

echo "== teknis & keamanan =="
HASH_PREFIX=$(psql "$DB_CONN" -Atc "SELECT left(password_hash,7) FROM users WHERE username='admin'")
record A18 "hash password bcrypt cost 12" '$2a$12$' "$HASH_PREFIX"
TOKEN_HASH_SHAPE=$(psql "$DB_CONN" -Atc "SELECT token_hash ~ '^[0-9a-f]{64}$' FROM refresh_tokens LIMIT 1")
record A19 "refresh token disimpan sebagai hash 64 hex" "t" "$TOKEN_HASH_SHAPE"

ACTUAL_WITHOUT_CT=$(curl -s -o /tmp/stokku-e2e-body.json -w '%{http_code}' -X POST "$BASE_URL/satuan" \
	-H "Authorization: Bearer $ADMIN_TOKEN" --data '{"nama_satuan":"tanpa-json"}')
record A15 "POST tanpa Content-Type JSON" "415" "$ACTUAL_WITHOUT_CT"

python3 - <<'PY' >/tmp/stokku-e2e-big.json
print('{"username":"admin","password":"' + 'a' * 1100000 + '"}')
PY
ACTUAL_BIG=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE_URL/auth/login" \
	-H 'Content-Type: application/json' --data-binary @/tmp/stokku-e2e-big.json)
record A14 "body lebih dari 1 MB" "413" "$ACTUAL_BIG"
call PATCH "/users/$KASIR1_ID/role" "$ADMIN_TOKEN" '{"role":"gudang"}'
record R27a "naikkan role kasir1 ke gudang" "200" "$ACTUAL"
call GET /pengadaan "$KASIR1_TOKEN"
record R27b "token lama masih membawa role kasir" "403" "$ACTUAL"
NEW_KASIR1_TOKEN=$(login_ok kasir1 "$TEST_PASS")
call GET /pengadaan "$NEW_KASIR1_TOKEN"
record R27c "token baru membawa role gudang" "200" "$ACTUAL"
call PATCH "/users/$KASIR1_ID/role" "$ADMIN_TOKEN" '{"role":"kasir"}'
record R27d "kembalikan role kasir1" "200" "$ACTUAL"

login gudang1 "$TEST_PASS"
GUDANG_REFRESH=$(jget '.data.refresh_token')
call POST /auth/logout "" "{\"refresh_token\":\"$GUDANG_REFRESH\"}"
record A12a "logout gudang" "200" "$ACTUAL"
call POST /auth/refresh "" "{\"refresh_token\":\"$GUDANG_REFRESH\"}"
record A12b "refresh setelah logout" "401" "$ACTUAL"

reset_limiter
RATE_SEQ=""
for _ in 1 2 3 4 5 6; do
	call POST /auth/login "" '{"username":"kasir2","password":"salahsekali9"}'
	RATE_SEQ="${RATE_SEQ}${ACTUAL},"
done
RATE_SEQ="${RATE_SEQ%,}"
RATE_HEADER=$(curl -s -D - -o /dev/null -X POST "$BASE_URL/auth/login" \
	-H 'Content-Type: application/json' --data '{"username":"kasir2","password":"salahsekali9"}' |
	tr -d '\r' | awk -F': ' 'tolower($1)=="retry-after"{print $2}')
if [[ "$RATE_HEADER" =~ ^[0-9]+$ ]]; then RATE_HEADER_OK="ada"; else RATE_HEADER_OK="tidak"; fi
record A17 "6 login gagal: 401x5 lalu 429 + Retry-After" "401,401,401,401,401,429/ada" "$RATE_SEQ/$RATE_HEADER_OK"

echo
echo "== ringkasan =="
echo "lulus=$PASSED gagal=$FAILED"
echo "hasil detail: $RESULT_FILE"
[ "$FAILED" -eq 0 ]
