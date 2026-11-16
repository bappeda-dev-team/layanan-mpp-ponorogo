# CAPTCHA login mandiri empat karakter

GET /api/v1/auth/captcha memakai Basic Auth aplikasi yang sama dengan login. Respons tetap envelope statusCode/success/message/data. Data berisi captchaId, image (PNG data URL), expiresAt (WIB). Frontend menampilkan `<img src={data.image}>`, menyediakan input empat karakter, dan tombol refresh yang mengambil challenge baru.

```json
{
  "email": "ilham@mail.com",
  "password": "admin123",
  "captcha_id": "ID_64_HEX_DARI_ENDPOINT_CAPTCHA",
  "captcha_answer": "AB23"
}
```

Jawaban di atas contoh, bukan kode tetap. Semua role menggunakan alur yang sama. Kapital jawaban tidak dibedakan. Challenge dibuat memakai crypto/rand, empat karakter dari huruf besar dan angka (tanpa 0/1/I/O yang mudah tertukar). Gambar dibuat backend dengan glyph raster dan noise ringan, tanpa font eksternal, penyedia CAPTCHA pihak ketiga atau koneksi internet.

Jawaban disimpan di Redis sebagai HMAC menggunakan master key PII yang sudah ada; tidak ada jawaban plaintext. ID challenge acak dan jawaban terikat pada ID. Challenge juga terikat hash IP klien. Masa berlaku lima menit, sekali dipakai. Jawaban salah empat karakter tetap menghabiskan challenge; field ID/format jawaban yang tidak valid ditolak sebelum pemeriksaan database. Salah/kedaluwarsa/replay mendapat 400. Tidak ada endpoint yang mengembalikan jawabannya.

Urutan login: Basic Auth → validasi payload → cek cooldown login → consume CAPTCHA secara atomik → bcrypt/akun → validasi shift bila operator → sesi dan absensi. CAPTCHA salah tidak menambah counter password. Setelah CAPTCHA lolos, password salah atau penugasan tidak aktif tetap menghabiskannya. Request 429 karena cooldown ditolak sebelum CAPTCHA dikonsumsi. Ambil challenge baru setiap percobaan yang sudah diproses; jangan retry diam-diam dengan challenge lama.

Penerbitan challenge dibatasi 60 per IP per lima menit, termasuk challenge yang sudah dikonsumsi; request tambahan 429. Key challenge kedaluwarsa otomatis setelah lima menit; counter penerbitan terpisah tetap menghitung challenge yang sudah dipakai. Tidak mengubah counter salah password/login sukses yang sudah disepakati. CAPTCHA adalah lapisan tambahan terhadap pembatasan login tersebut.

Implementasi: auth/entity/captcha.go, auth/service/captcha.go, auth/repository/redissecurity/store.go dan auth/handler/http.go. Gambar: platform/security/captcha. Penyimpanan CAPTCHA dan limiter memakai Redis. Akun, sesi, dan absensi tetap PostgreSQL. Lihat docs/redis-auth.md. Tidak ada package JWT atau perubahan mekanisme Bearer token.

Migrasi 017_login_captcha.sql sudah diterapkan terpisah di database lokal. Tidak perlu mengubah .env; PII_MASTER_KEY harus tetap dipertahankan. Migrasi pendaftaran 016 kemudian sudah diaktifkan dengan persetujuan pengguna pada fitur akun masyarakat. Restart backend agar endpoint dan field baru aktif.

Postman: jalankan Get CAPTCHA 4 Karakter, buka Visualize, isi captcha_answer, lalu Login. Collection menyimpan captcha_id otomatis dan menghapus jawaban sebelumnya setelah refresh. Tidak ada bypass testing di aplikasi. Tes integrasi memakai fixture challenge langsung di schema database sementara, bukan endpoint untuk mendapatkan jawaban.
