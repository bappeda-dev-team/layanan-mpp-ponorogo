# Basic Auth aplikasi dan Swagger

## Credential

Username: **mallpelayananpublikpng**. Password acak disimpan hanya di `.env` pada **BASIC_AUTH_PASSWORD**; username berasal dari **BASIC_AUTH_USERNAME**. Nilai asli tidak dimasukkan ke source, HTML/JS Swagger, OpenAPI, collection, ZIP atau `.env.example`.

Dua lapisan ini berbeda:

| Tujuan | Credential |
|---|---|
| Membuka Swagger dan memanggil API login | HTTP Basic Auth aplikasi |
| Identitas/role pegawai pada API staff | Bearer token dari hasil login email/password akun |

Basic token adalah `Basic base64(username:password)` pada header Authorization. Postman Basic Auth membentuknya otomatis; tidak perlu membuat token manual. Basic bukan akun Super Admin/Admin IPP, tidak menghasilkan role, dan tidak dapat dipakai untuk melewati otorisasi.

## API login

POST `/api/v1/auth/login`

- Authorization: **Basic Auth** → username `mallpelayananpublikpng`, password dari BASIC_AUTH_PASSWORD.
- Body tetap akun pegawai:

```json
{"email":"admin.dpmptsp@mpp.local","password":"PASSWORD_ADMIN_DARI_ENV_LOKAL"}
```

Basic hilang/salah → 401 dengan WWW-Authenticate: Basic. Basic benar tetapi akun salah → 401 generik akun. Operator tetap wajib shift aktif. Account login yang berhasil mengembalikan data.accessToken (Bearer), role, dan scope IPP seperti sebelumnya.

Registrasi operator melalui POST `/api/v1/admin/pegawai` **tetap memerlukan Bearer Admin IPP**, bukan Basic saja. Login aplikasi tidak menggantikan login pegawai. Semua API katalog/workforce yang sudah dilindungi tetap memakai Bearer + pengecekan role/scope/shift; header Authorization tidak diisi dua scheme sekaligus.

Tidak ada self-registration publik. Bila kelak ditambah registrasi publik, barulah endpoint tersebut bisa memakai gate Basic sesuai kebutuhan. Login pengguna melalui body tidak menerima role/loket dari client.

## Membuka Swagger

1. Restart backend dari source terbaru (tidak perlu migration).
2. Buka **http://localhost:8080/swagger/**.
3. Browser meminta username/password HTTP Basic. Isi credential aplikasi di atas.
4. Klik **Authorize** di Swagger. Isi **BasicAuth** dengan username/password aplikasi untuk menguji POST /auth/login.
5. Jalankan POST /auth/login menggunakan email/password akun Admin IPP, Operator atau Super Admin.
6. Salin `data.accessToken`, lalu masukkan ke **BearerAuth** melalui Authorize (tanpa awalan `Bearer ` pada field token).
7. Jalankan endpoint sesuai role. BasicAuth hanya dipakai operation login; API staff menggunakan BearerAuth.

Seluruh asset dan `/swagger/openapi.json` juga dilindungi Basic. Schema tertanam dalam binary dan server URL relatif ke origin saat ini, sehingga mencoba dari localhost/127.0.0.1/port lain tetap menuju server yang sedang dibuka. Asset Swagger UI 5.34.1 dibundel lokal; tidak menggunakan CDN saat runtime. Authorization Swagger tidak dipersist ke localStorage. Role tidak berubah hanya karena pengguna membuka Swagger.

Browser dapat mengirim cached Basic credentials pada request lain di origin yang sama. Middleware memperlakukannya sebagai tamu pada endpoint publik, bukan identitas pegawai. Endpoint staff tetap 401 tanpa Bearer yang valid. Cache login HTTP Basic browser berbeda dari session pegawai; `/auth/logout` mencabut Bearer, tidak menjanjikan menghapus credential Basic dari browser.

## Postman

Import collection **Auth v3 + Basic** terbaru dan gunakan environment yang sama.

Tambahkan/isi:
- basic_username: mallpelayananpublikpng
- basic_password: nilai BASIC_AUTH_PASSWORD dari .env lokal

Request login memakai Basic; request staff tetap mewarisi Bearer Admin/Operator/Super sesuai folder. Collection Authentication menyediakan uji login tanpa Basic dan Basic salah (401), serta request untuk Swagger UI/spec. Jangan menimpa environment yang sudah berisi password lokal saat import; cukup tambahkan dua variable baru. ZIP menggunakan environment tersanitasi, tanpa password/token lokal.

## Catatan teknis dan pengujian

Config Basic wajib diisi dan divalidasi saat startup; default kosong tidak membuka akses. Perbandingan username/password memakai SHA-256 + constant-time comparison. Credential tidak dicetak pada log. Response error tetap envelope empat field yang sama. Basic Auth menggunakan base64, bukan enkripsi; saat diakses di luar localhost gunakan HTTPS. Referensi: [Swagger Basic Authentication](https://swagger.io/docs/specification/v3_0/authentication/basic-authentication/).

Test meliputi: Basic kosong/salah/benar, proteksi seluruh asset Swagger, Basic tidak memberikan role, login tetap membatasi shift, Bearer/RBAC tidak berubah, dan OpenAPI valid. Backend tetap development-only sesuai konfigurasi proyek.
