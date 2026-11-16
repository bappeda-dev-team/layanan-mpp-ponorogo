# Log error API di terminal

Middleware `internal/platform/httpserver/error_logger.go` dipasang sebelum recovery, middleware umum, dan autentikasi di `internal/bootstrap/app.go`. Semua HTTP response dengan status >=400 dicatat satu baris, termasuk penolakan Basic/Bearer, validasi, konflik, 404/405, dan panic yang ditangani recovery.

```text
16-11-2026 POST /api/v1/admin/loket 409 Nomor loket sudah digunakan pada IPP ini
16-11-2026 POST /api/v1/auth/login 401 Basic authentication required
16-11-2026 POST /api/v1/jenis-layanan/verifikasi 403 Akses ditolak
```

Format: `dd-mm-yyyy METHOD API HTTP_ERROR_CODE MESSAGE`. Tanggal memakai Asia/Jakarta. `error_code` adalah status HTTP, bukan kode SQL. Message memakai pesan respons publik; detail error internal dan isi SQL tidak dicetak logger ini. Request berhasil tidak dicatat oleh middleware error ini.

Log error dibungkus ANSI merah (`31m`) dan di-reset sesudah pesan. Log ditulis ke stderr, sehingga terlihat pada terminal `make run`. Tidak ada dependency baru atau perubahan .env. URL memakai template route Gin (`:id`) untuk menghindari pencatatan identifier. URL tidak terdaftar ditulis `<unmatched>`. Header, query string, body request, token, password, dan data respons tidak ikut dicetak. Baris baru/kontrol pada message diubah menjadi spasi agar tidak memalsukan baris log. Buffer hanya menyimpan maksimal 8 KB dari respons error; untuk respons non-JSON/terpotong dipakai pesan standar HTTP.

Logger ini tidak mengubah envelope respons API, database, atau pengaturan log startup/recovery yang sudah ada. Jalankan ulang backend agar middleware baru aktif.
