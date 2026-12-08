> Seed terbaru mengisi dummy IPP dan satu akun Super Admin terkonfigurasi. `make seed` tidak membuat Admin IPP, operator, jenis layanan, layanan, jadwal, atau standar. Data existing tidak dihapus. Lihat [panduan seed IPP](docs/seed-ipp.md).

# Backend MPP — demo API PostgreSQL

Alur: lihat IPP/jenis/layanan → kirim data pemohon dummy dan tanggal → terima token barcode → ambil gambar CODE_128 → scan token untuk membaca snapshot seluruh pendaftaran. Scan tidak menerbitkan nomor antrean. Satu barcode mencakup beberapa jenis/IPP.

## Jalankan lokal

Prasyarat: Go 1.25+, PostgreSQL dengan database target yang sudah dibuat, dan Redis.
Salin `.env.example` ke `.env` jika belum ada dan isi koneksi, Basic Auth, serta
`PII_MASTER_KEY`. Pertahankan kunci yang sama untuk database lama.

```sh
make run
```

Startup menerapkan migrasi yang belum tercatat, mengisi master IPP, dan
membuat Super Admin jika kedua variabel `SEED_SUPERADMIN_*` diisi. Akun yang
sudah ada dipertahankan. Jika tidak ingin seed akun, kosongkan kedua variabel.
Migrasi dan seed berjalan dalam satu transaksi sebelum API mulai menerima
request. File migrasi yang sudah tercatat divalidasi berdasarkan checksum.
Tambahkan file bernomor baru untuk perubahan skema berikutnya.

Untuk database lama yang dibuat sebelum ada riwayat migrasi, verifikasi file
SQL terakhir yang benar-benar telah diterapkan, lalu catat sebagai baseline
pada startup pertama. Contoh ini hanya untuk database yang sudah lengkap
sampai migrasi 031:

```sh
DB_MIGRATION_BASELINE=031_unique_shift_name_per_day_group.sql make run
```

Runner mencatat file sampai baseline dan menjalankan sisanya. Untuk database
baru, biarkan variabel baseline kosong. `make db`, `make migrate`, dan
`make seed` tetap tersedia untuk pengecekan atau pemeliharaan manual.
`make db` mengecek koneksi PostgreSQL. API default di port 8080 dan hanya
untuk development. Jalankan `make test` untuk vet, unit test, dan race test.

## Jalankan dengan Docker Compose

Prasyarat: Docker dengan Compose v2. Salin `.env.example` ke `.env` jika belum ada,
lalu isi `POSTGRES_PASSWORD`, `BASIC_AUTH_PASSWORD`, dan `PII_MASTER_KEY`.
Untuk instalasi baru, buat kunci PII dengan `openssl rand -base64 32`, lalu simpan
hasilnya di `.env`. Pertahankan kunci yang sama jika database sudah berisi data.
Isi variabel `SEED_SUPERADMIN_*` jika ingin membuat akun Super Admin saat startup.
Untuk volume PostgreSQL lama, gunakan `DB_MIGRATION_BASELINE` sesuai petunjuk di atas.

```sh
docker compose up -d --build
docker compose ps
docker compose logs -f api
```

Dockerfile menjalankan `go vet ./...` dan `go test -count=1 ./...` sebelum
membangun binary; build berhenti jika salah satu pemeriksaan gagal. Untuk hanya
menjalankan tahap pengujian gunakan `make test-docker`. Layer pengujian dapat
memakai cache Docker; tambahkan `--no-cache` pada `docker build --target test .`
untuk memaksa eksekusi ulang. Tes integrasi database/Redis dilewati jika
`TEST_DATABASE_URL`/`TEST_REDIS_URL` tidak diisi; tahap ini tidak memvalidasi
koneksi layanan Compose. `make test` lokal juga menjalankan race detector.

API tersedia di http://localhost:8080 dan Swagger di http://localhost:8080/swagger/.
Compose membuat database target saat inisialisasi volume baru, menunggu PostgreSQL
dan Redis, lalu menjalankan startup API yang menerapkan migrasi dan seed otomatis. Backend masih memakai `APP_ENV=development` sesuai batasan
aplikasi. Image berisi binary API dan runner database; migrasi SQL serta Swagger
tertanam di binary, dan `.env` tidak dimasukkan ke image.

Compose menggunakan host internal `db` dan `redis`, sehingga `DATABASE_URL`,
`REDIS_URL`, dan `HTTP_ADDR` lokal di `.env` tidak perlu diubah. PostgreSQL tersedia
di host pada `127.0.0.1:5433`; Redis hanya tersedia di jaringan Compose.
Port API dan PostgreSQL dapat diganti lewat `API_PORT` dan `POSTGRES_PORT`.
Untuk menjalankan Go lokal dengan PostgreSQL Compose, arahkan `DATABASE_URL` lokal
ke port 5433; konfigurasi Redis lokal tetap harus disediakan sendiri.

```sh
docker compose stop
# Menghapus container dan jaringan, mempertahankan data PostgreSQL/Redis.
docker compose down
```

Data disimpan pada volume `mpp_data` dan `redis_data`. Hindari `docker compose down -v`
jika data masih dibutuhkan. Jika volume PostgreSQL sudah ada, gunakan kredensial
volume tersebut; mengubah password di `.env` tidak mengubah password database existing.

## Pemeriksaan sebelum commit

Jalankan sekali setelah clone:

```sh
make install-hooks
```

Hook memeriksa whitespace dan format `gofmt` pada versi file yang sudah
di-stage. Jika format gagal, format file yang disebut dan stage perubahan
formatnya. Jalankan `make test` untuk vet, tes, dan race detector.

## Development dengan hot reload

Jalankan `make dev` untuk memakai Air v1.63.0 (diunduh pada pemakaian pertama).
PostgreSQL dan Redis sesuai `.env` harus sudah berjalan. Hentikan API lama terlebih
dahulu agar port 8080 tersedia. Setiap perubahan kode Go, `go.mod`, `go.sum`, SQL,
aset Swagger, atau `.env` akan memicu build ulang dan restart API otomatis.
File `_test.go` tidak memicu restart; jalankan `make test` untuk pengujian.
Jika build gagal, Air menampilkan error dan menunggu perbaikan kode.

Untuk menjalankan seluruh layanan lewat Docker dengan hot reload:

```sh
make dev-docker
# Atau:
docker compose -f compose.yaml -f compose.dev.yaml up --build
```

Source lokal dipasang ke container dan perubahan dideteksi dengan polling agar
berfungsi di Docker Desktop. Cache Go disimpan pada volume khusus development.
Mode ini memakai target image `dev`; build image biasa tetap menjalankan tahap tes.
Setiap restart memeriksa checksum migrasi dan menerapkan file baru sebelum membuka API.

Pada Docker, konfigurasi environment berasal dari Compose. Setelah mengubah nilai
`.env`, jalankan ulang `make dev-docker` agar container dibuat ulang dengan nilai
terbaru. Untuk kembali ke image runtime biasa gunakan
`docker compose up -d --build`. Hot reload otomatis me-restart proses Go; koneksi
aktif dapat terputus sementara saat proses diganti.

## Endpoint

| Method | Path | Fungsi |
|---|---|---|
| GET | /health | Status proses |
| GET | /ready | Konektivitas PostgreSQL |
| GET | /api/v1/ipp | List IPP |
| GET | /api/v1/jenis-layanan | Jenis beserta layanan, jadwal, dan standar pelayanan |
| GET | /api/v1/layanan | List layanan aktif/disetujui |
| POST | /api/v1/pendaftaran | Simpan pendaftaran, terima token barcode |
| POST | /api/v1/barcode/image | PNG CODE_128 1200×200 dari token |
| POST | /api/v1/barcode/scan | Detail pendaftaran dari token, tanpa perubahan |

List mendukung `page` (default 1), `limit` (default 20, maksimum 100); jenis/layanan mendukung `kode_ipp` dan `jenis_id`. Unknown filter menghasilkan list kosong. Response JSON selalu memakai tepat empat field: success, statusCode, message, data. Error tanpa detail memakai data:null. Pagination endpoint yang masih mendukungnya tersedia di header X-Pagination-Page/Limit/Total. Request ID tersedia di header X-Request-ID. Lihat docs/api-response.md untuk helper yang bisa di-import. Gambar sukses berupa image/png. Invalid input 400; token valid tetapi tidak ditemukan 404; DB/error lain 500 dengan pesan aman; readiness DB gagal 503 DATABASE_UNAVAILABLE. Nomor antrean selalu null.

```sh
curl http://localhost:8080/api/v1/jenis-layanan
curl -X POST http://localhost:8080/api/v1/pendaftaran \
 -H 'Content-Type: application/json' \
 -d '{"pemohon":{"nama":"Pemohon Dummy","nik":"0000000000000001","telepon":"080000000000","alamat":"Alamat dummy"},"tanggal_kunjungan":"2099-01-02","layanan_ids":["184526","295731","962048"]}'
# Salin data.barcode_token dari response ke TOKEN, bukan NIK/id pendaftaran.
curl -X POST http://localhost:8080/api/v1/barcode/scan \
 -H 'Content-Type: application/json' -d '{"barcode_token":"TOKEN"}'
curl -X POST http://localhost:8080/api/v1/barcode/image \
 -H 'Content-Type: application/json' -d '{"barcode_token":"TOKEN"}' -o barcode.png
```

Frontend menyimpan `barcode_token` dari hasil create; gunakan fetch POST image → blob untuk `<img>`. Scanner menghasilkan teks token yang dikirim ke scan. Kehilangan token asli tidak bisa dipulihkan dari hash; tidak ada endpoint cetak ulang berdasarkan ID publik.

Import `api/mpp.postman_collection.json`; jalankan request sesuai urutan. Script create menyimpan token otomatis di variable koleksi. Kontrak OpenAPI: `api/openapi.json`. Batas demo dan keputusan terbuka: `docs/decision-log.md`. Setiap POST pendaftaran membuat demo baru; belum ada penggabungan/kuota/jadwal produksi.

Tes integrasi PostgreSQL tersedia di `internal/registration/repository/postgres_test.go`. Untuk menjalankannya setelah database lokal siap:

```sh
TEST_DATABASE_URL="$DATABASE_URL" go test -v ./internal/registration/repository
```

Gunakan database khusus dummy: tes menerapkan migration/seed dan menghapus pendaftaran milik tes saat selesai. Tanpa TEST_DATABASE_URL tes integrasi berstatus skip. Pada lingkungan pengerjaan Docker daemon belum berjalan, sehingga tes PostgreSQL nyata belum diverifikasi.

## Revisi katalog MPP Digital

Setelah update: `make migrate && make seed`, lalu restart backend. Ada API input jadwal per jenis dan standar pelayanan 14 komponen per layanan. Panduan dan batas demo: [docs/catalog.md](docs/catalog.md). Contoh body lengkap: [api/standar-pelayanan-dummy.json](api/standar-pelayanan-dummy.json). Import ulang koleksi Postman untuk 14 request terbaru.

Revisi skema migrations: gunakan `make migrate && make seed` melalui runner Go (termasuk upgrade kondisional), bukan mengeksekusi berkas 005 langsung di SQL Editor. Lihat [docs/migration-revision.md](docs/migration-revision.md).

Migration pendaftaran (006) telah dihapus atas permintaan pengguna. Ini tidak menghapus tabel/data yang sudah ada. Setelah reset database, pendaftaran/barcode tidak dapat digunakan sampai skemanya disiapkan kembali; katalog, jadwal, dan standar tetap tersedia. Untuk pengujian katalog gunakan api/mpp-catalog.postman_collection.json.

## CRUD jenis layanan

GET all jenis kini mengikuti contoh baru: jenis+kuota+jadwal, tanpa layanan[] dan pagination. Status otomatis dihitung dari jadwal Asia/Jakarta. Panduan: [docs/jenis-layanan.md](docs/jenis-layanan.md). Import [collection CRUD jenis](api/mpp-jenis-layanan.postman_collection.json). Setelah update jalankan `make migrate` dan restart backend.

Filter baru: GET `/api/v1/ipp/2.12.01/jenis-layanan` dan GET `/api/v1/jenis-layanan/162407/layanan`. Respons memakai statusCode, success, message, data; semua key data camelCase. Body CRUD masih snake_case. Restart backend dan import ulang collection Postman setelah update.

## Login, pegawai, loket, shift, dan approval

Jalankan `make migrate && make seed`, lalu restart API. Password dummy lokal berada di `.env` pada DUMMY_SUPERADMIN_PASSWORD dan DUMMY_ADMIN_IPP_PASSWORD. Email Super: superadmin@mpp.local; Admin: admin.<kode_ipp>@mpp.local. Tidak ada credential asli dalam Postman.

Satu API login: POST /api/v1/auth/login. Admin membuat operator/loket/shift/penugasan hanya untuk IPP sendiri. Login Operator sesuai shift sekaligus absensi; logout mencatat pulang. Hanya Super Admin approve/reject satu paket jenis beserta isi; perubahan membuat paket tersembunyi sampai disetujui ulang. Seed pending tidak tampil pada GET publik.

Panduan lengkap: [docs/auth-workforce.md](docs/auth-workforce.md). Import [collection authentication/workforce (27 request)](api/mpp-auth-workforce.postman_collection.json). Collection katalog lama kini memerlukan admin_token untuk mutation. Akun/proses ini development-only; bukan klaim siap production.

## Collection Postman per fitur

Tersedia 8 collection di [api/postman](api/postman/README.md): authentication, pegawai, gerai/loket, shift/penugasan, absensi, jenis/jadwal, layanan/standar, dan pengajuan/persetujuan. Import bersama environment MPP Local — Per Fitur; token/ID otomatis dibagi lintas collection. Paket ZIP: [MPP_Postman_Per_Fitur.zip](api/MPP_Postman_Per_Fitur.zip). Ekstrak ZIP sebelum import JSON. Ikuti urutan pada panduan; approve/reject dan delete adalah request pilihan, bukan Run All.

## Basic Auth aplikasi dan Swagger

Swagger tersedia di **http://localhost:8080/swagger/** dengan Basic username **mallpelayananpublikpng**, password dari **BASIC_AUTH_PASSWORD** pada `.env`. API login juga memakai Basic Auth sebelum email/password akun. Registrasi pegawai dan API staff tetap memakai Bearer Admin IPP sesuai role. Panduan: [docs/basic-auth-swagger.md](docs/basic-auth-swagger.md). Tidak perlu migration; restart backend setelah update.

## Reset database dummy

Hentikan backend. `make migrate-down CONFIRM=layanan_mpp_ponorogo` menghapus seluruh tabel aplikasi beserta datanya. `make reset CONFIRM=layanan_mpp_ponorogo` menghapus lalu migrate+seed atomik. Tidak dijalankan otomatis. Rincian dan batasan: [docs/database-reset.md](docs/database-reset.md).

Panduan struktur domain, padanan Spring Boot, dan lokasi hashing/enkripsi/token: [Arsitektur DDD](docs/architecture-ddd.md). Entry point server: `go run ./cmd/app`; `make run` dan `go run .` tetap didukung.

API jadwal publik, cek tanggal, kuota pendaftaran, pembatalan, dan CRUD hari libur: [Panduan Jadwal & Availability](docs/jadwal-availability.md). Migrasi 016 sudah diaktifkan setelah persetujuan pengguna, bersama akun masyarakat dan kepemilikan pendaftaran.

Login sekarang memerlukan CAPTCHA gambar 4 karakter: [Panduan CAPTCHA](docs/login-captcha.md). Get CAPTCHA dan login sama-sama memakai Basic Auth aplikasi.

Redis sekarang diperlukan untuk CAPTCHA dan pembatasan login. `.env` lokal memakai Redis 127.0.0.1:6379 dengan namespace MPP; akun/sesi/absensi tetap PostgreSQL. [Panduan Redis dan cutover](docs/redis-auth.md). Tidak perlu migrate atau seed untuk perubahan ini.

[Registrasi/login masyarakat, booking guest/user, dan riwayat](docs/user-masyarakat.md). Collection: api/postman/10_user_masyarakat.postman_collection.json.

## Penugasan mingguan

POST `/api/v1/admin/penugasan` kini memakai `hari: ["Senin", "Rabu"]`, tanpa `tanggal`. Jalankan `make migrate` lalu restart backend untuk mengonversi penugasan lama. Login mengikuti hari dan jam shift, termasuk lintas tengah malam; absensi tetap per tanggal. Lihat [panduan penugasan mingguan](docs/penugasan-mingguan.md).
