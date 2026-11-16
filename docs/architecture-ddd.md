# Struktur folder berdasarkan fitur

Kelompok backend mengikuti folder API yang disepakati: Auth, Pegawai, Shift & Penugasan, Loket, dan Absensi. Domain katalog dan pendaftaran tetap terpisah. Setiap fitur mempunyai entity, service, repository, dan handler sendiri.

```text
internal/
  auth/                   # Login, logout, profil, sesi, konteks operator
    entity/
    service/
    repository/
    handler/
  pegawai/                # Membuat Admin IPP/operator dan list operator
    entity/
    service/
    repository/
    handler/
  shiftpenugasan/         # Shift dan penugasan operator
    entity/
    service/
    repository/
    handler/
  loket/                  # Tambah dan list loket IPP
    entity/
    service/
    repository/
    handler/
  absensi/                # Rekap kehadiran operator
    entity/
    service/
    repository/
    handler/
  catalog/                # Jenis, layanan, jadwal, standar, verifikasi
    entity/
    service/
    repository/
    handler/
  registration/           # Prototype pendaftaran/barcode
    entity/
    service/
    repository/
    handler/
  bootstrap/app.go        # Merangkai semua service/repository/handler
  platform/
    security/
      password/           # bcrypt
      hashing/            # SHA-256 dan HMAC
      encryption/         # AES-GCM
      token/              # Opaque random token
    pii/                  # Format NIP/email dan derivasi kunci PII
    dbaccess/             # Mapping error SQL dan pemeriksaan scope Admin IPP
    httpserver/           # Basic Auth, middleware role, request limit
    swagger/
  integration/            # Tes lintas fitur
  testsupport/            # Fixture schema database sementara
cmd/
  app/main.go             # Entry point server
  db/main.go              # CLI migration/seed
main.go                   # Kompatibilitas go run .
pkg/
  apiresponse/            # Envelope dan camelCase JSON
  apperror/               # Error aplikasi
  httpinput/              # Decoder JSON ketat
```

## Panduan untuk programmer Spring Boot

| Spring Boot | Folder Go | Tanggung jawab |
|---|---|---|
| Controller / DTO | `handler` | Route, input dan respons HTTP |
| Service | `service` | Use case, validasi dan interface repository |
| Entity / model | `entity` | Model fitur; bukan wajib satu package per tabel |
| Repository implementation | `repository` | SQL, JOIN, transaksi dan locking |
| DI configuration | `bootstrap/app.go` | Memasang implementasi dependency |

Alur panggilan: **handler → service → interface repository → implementasi PostgreSQL**. Interface dimiliki service pemakainya. Tiap fitur memakai repository sendiri; tidak ada lagi service/repository `workforce` gabungan. Folder `identity` kini bernama `auth`.

Absensi masuk/pulang tetap ditulis dalam transaksi login/logout di `auth/repository` agar sesi dan kehadiran konsisten. Fitur `absensi` menangani rekap. `pegawai` menangani pembuatan akun; `auth/entity` menyediakan principal/role untuk otorisasi lintas fitur. Shift dan penugasan disatukan karena penugasan bergantung langsung pada jadwal shift.

Sebagian list memakai projection JSON SQL. Untuk mengubah field list tersebut, sesuaikan query pada repository fitur dan tes kontraknya. Respons POST typed berada di handler masing-masing.

## Keamanan

`platform/security` memisahkan bcrypt, hash/HMAC, enkripsi, dan generator token. Login tetap memakai opaque Bearer token dan revocation di `auth_sessions`, bukan JWT. Tidak ada package JWT kosong. Perubahan mekanisme token perlu tugas autentikasi tersendiri.

Format token, ciphertext, derivasi kunci PII, TTL, aturan role, dan API tidak diubah oleh pemisahan folder ini. Tidak perlu mengganti `.env` atau menjalankan migrate/seed untuk refactor. Migrasi unik shift 012 dari pekerjaan sebelumnya tetap memerlukan penyelesaian data duplikat lama.

## Postman

Import `api/postman/MPP_Fitur_Backend.postman_collection.json` dan environment lokal. Folder utamanya:

- Auth: Login Admin & Operator, Logout, Profile. Satu login juga dapat dipakai Super Admin.
- Pegawai: Add Admin IPP & Operator, List.
- Shift & Penugasan: Add Shift, Add Penugasan, List Shift, List Penugasan.
- Loket: Add Loket, List Loket.
- Absensi, IPP, Jenis Layanan, Layanan & Standar, Verifikasi Jenis Layanan.

Isi `login_email` dan `login_password`. Login menyimpan `token` serta token sesuai role (`admin_token`, `super_token`, `operator_token`). Folder fitur menggunakan token sesuai izin. Saat Add Pegawai dengan akun Super Admin, tambahkan `kode_ipp` pada body. Dengan Admin IPP, jangan kirim `kode_ipp`. Jalankan manual; logout/delete/approve/reject bukan urutan Run All.

Collection lama tetap tersedia untuk skenario rinci dan tes negatif; collection baru adalah tampilan utama sesuai gambar.

## Menjalankan

```sh
make run
# atau
 go run ./cmd/app
```

`go run .` tetap didukung. Rujukan pengelompokan domain: [bagian 3 artikel DDD](https://medium.com/@smart_byte_labs/organize-like-a-pro-a-simple-guide-to-go-project-folder-structures-e85e9c1769c2).

Fitur tambahan: `internal/jadwal` menangani kalender publik dan availability; `internal/harilibur` menangani CRUD Super Admin. Masing-masing memiliki entity/service/repository/handler. Registration menggunakan policy availability yang sama dalam transaksi kuota, bukan menambahkan aturan kalender kedua. Schema fitur ini sudah diaktifkan dengan persetujuan pengguna pada penambahan akun masyarakat.

Transient auth kini di `internal/auth/repository/redissecurity`, dikonfigurasi dari `internal/platform/redisclient`. Port `auth/service/security.go` memisahkannya dari repository PostgreSQL. Lihat docs/redis-auth.md.

Akun masyarakat berada di `internal/user` (entity/service/repository/handler), terpisah dari auth pegawai. Registrasi langsung aktif. Pendaftaran/kuota kini sudah diaktifkan setelah persetujuan pengguna; relasi pemilik berasal dari sesi user. Lihat docs/user-masyarakat.md untuk status migrasi terbaru.
