> Seed terbaru mengisi dummy IPP dan satu akun Super Admin terkonfigurasi. `make seed` tidak membuat Admin IPP, operator, jenis layanan, layanan, jadwal, atau standar. Data existing tidak dihapus. Lihat [panduan seed IPP](docs/seed-ipp.md).

# Backend MPP — demo API PostgreSQL

Alur: lihat IPP/jenis/layanan → kirim data pemohon dummy dan tanggal → terima token barcode → ambil gambar CODE_128 → scan token untuk membaca snapshot seluruh pendaftaran. Scan tidak menerbitkan nomor antrean. Satu barcode mencakup beberapa jenis/IPP.

## Jalankan lokal

Prasyarat: Go 1.25+ dan PostgreSQL lokal yang sudah berjalan. Buat database `layanan_mpp_ponorogo` terlebih dahulu. Sesuaikan host, port (biasanya 5432), username dan password DATABASE_URL di `.env`. API memakai port 8080.

```sh
cp .env.example .env
# Ganti POSTGRES_PASSWORD dan password pada DATABASE_URL dengan nilai lokal yang sama.
make db
make migrate
make seed
make run
```

Semua perintah Makefile membaca `.env` otomatis dan memakai PostgreSQL lokal, tanpa Docker. `make db` hanya mengecek koneksi, bukan membuat database. Restart API tidak menghapus pendaftaran. Migration dan seed aman dijalankan ulang. `make test` menjalankan vet, unit test, dan race test. Jangan gunakan NIK asli; contoh dummy 0000000000000001. CORS_ORIGIN harus sama dengan origin frontend (default http://localhost:3000). Untuk akses perangkat lain atur HTTP_ADDR secara eksplisit; backend ini hanya untuk development.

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
