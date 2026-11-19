# Registrasi dan login masyarakat

Kolom sesuai gambar disimpan pada tabel PostgreSQL `"user"`: user_id, nama, alamat, email, jenis_kelamin, tempat_lahir, tanggal_lahir, nomor_telepon, password. Nama tabel di-quote karena user merupakan identifier khusus PostgreSQL. Tempat lahir adalah nama kota (teks), sesuai konfirmasi. Akun langsung aktif, tanpa OTP. Tidak ada NIK pada akun karena tidak ada pada ERD yang diberikan; NIK pemohon tetap diisi saat booking.

- Email disimpan sebagai HMAC unik setelah trim/lowercase, bukan plaintext. Email hanya dapat ditampilkan dari input saat register/login; GET profil mengembalikan email null.
- Telepon dienkripsi AES-GCM dengan key derivation dan associated data khusus user/phone. Telepon bisa ditampilkan pada profil sendiri. Telepon tidak diwajibkan unik agar anggota keluarga dapat berbagi nomor kontak.
- Password disimpan bcrypt, menerima 1–72 byte sesuai kebijakan sebelumnya. Tidak pernah dikembalikan ke API.
- Gender memakai L atau P. Tanggal lahir YYYY-MM-DD, valid dan tidak boleh di masa depan. Nama, alamat, kota, dan telepon wajib.

## Endpoint

| Method | Endpoint | Auth |
|---|---|---|
| GET | /api/v1/user/auth/captcha | Basic aplikasi |
| POST | /api/v1/user/auth/register | Basic aplikasi + CAPTCHA |
| POST | /api/v1/user/auth/login | Basic aplikasi + CAPTCHA |
| GET | /api/v1/user/me | Bearer user |
| GET | /api/v1/user/riwayat | Bearer user |
| POST | /api/v1/user/auth/logout | Bearer user |

Body register:

```json
{
  "nama": "Ilham",
  "alamat": "Madiun",
  "email": "ilham@mail.com",
  "jenis_kelamin": "L",
  "tempat_lahir": "Madiun",
  "tanggal_lahir": "1998-04-07",
  "nomor_telepon": "081234567890",
  "password": "admin123",
  "captcha_id": "ID_DARI_CAPTCHA",
  "captcha_answer": "AB23"
}
```

Body login:

```json
{
  "email": "ilham@mail.com",
  "password": "admin123",
  "captcha_id": "ID_DARI_CAPTCHA_BARU",
  "captcha_answer": "AB23"
}
```

Contoh jawaban CAPTCHA bukan kode tetap. Ambil yang baru sebelum register/login. Registrasi tidak otomatis login. Login menggunakan email, terpisah dari staff. Akun dengan email sama pada pegawai dan user merupakan akun berbeda dan harus menggunakan endpoint masing-masing. CAPTCHA/limit masih Redis, dengan namespace counter user terpisah dari staff. Akun baru tidak bisa memilih role atau user_id. Token masyarakat berprefix usr_, mempunyai TTL 12 jam/revocation, dan disimpan sebagai hash di user_sessions. Token masyarakat ditolak dari API staff/admin, dan token staff ditolak dari API profil/riwayat masyarakat. Tidak ada absensi atau validasi shift untuk login masyarakat.

## Mendaftar pelayanan dan kuota

Field `nik` memakai tepat 16 digit angka. Pada registrasi akun, field ini opsional dan nilainya disimpan terenkripsi. Pada pendaftaran pelayanan, kirim `pemohon.nik`.

Registrasi akun berbeda dengan pendaftaran pelayanan. Setelah register/login, pengguna memilih jadwal lewat API jadwal/available, kemudian POST /api/v1/pendaftaran dengan tanggal_kunjungan dan layanan_ids. Sertakan Bearer token user untuk menautkan pendaftaran ke akun; jika tanpa token, tetap menjadi guest. Token tidak valid tidak otomatis diturunkan menjadi guest.

Body pendaftaran tetap:

```json
{
  "pemohon": {"nama": "Pemohon", "nik": "0000000000000001"},
  "tanggal_kunjungan": "2026-11-23",
  "layanan_ids": ["184526"]
}
```

Jangan kirim user_id pada body. Backend mengambil owner dari sesi yang sudah diautentikasi, bukan nama/NIK/email pemohon. Satu akun dapat mendaftarkan pemohon yang datanya diisi pada body, tetapi riwayat tetap dimiliki akun pembuat. Guest tidak otomatis dipindahkan ke akun dengan nama atau email serupa. Untuk guest, tindak lanjut masih menggunakan token barcode; token tersebut juga menjadi bukti kepemilikan saat membatalkan sesuai API yang sudah ada.

Kuota user dan guest berbagi aturan yang sama: satu slot per jenis unik per tanggal pada pendaftaran yang berhasil. Booking memeriksa jadwal, hari libur, revisi/approval dan kuota dalam transaksi. Tidak tersedia menghasilkan 409 tanpa memakai kuota. Pembatalan mengembalikan ketersediaan, tetap muncul sebagai canceled pada riwayat akun. Registrasi akun atau login sendiri tidak mengurangi kuota.

Riwayat hanya berisi snapshot pendaftaran dengan pendaftaran.user_id sama dengan sesi aktif. Tidak menerima user_id sebagai query sumber otoritas dan tidak menampilkan pendaftaran guest atau akun lain.

## Database

Pengguna telah menyetujui aktivasi kembali pendaftaran pada percakapan ini. Migrasi 016 (pendaftaran/jadwal/libur/kuota), 018 (user dan sesi), serta 019 (relasi nullable user_id pada pendaftaran) sudah diterapkan dalam satu transaksi pada database lokal tanpa menghapus data lama. Pendaftaran lama tetap guest karena user_id null. Tidak ada seed user otomatis, buat lewat registrasi. Data duplikat shift yang menghalangi migrasi 012 tidak disentuh.

Restart backend untuk memuat route baru. Tidak perlu menjalankan semua migration atau seed ulang. Jika memakai database baru, jalankan semua migration berurutan seperti biasa.

## Lokasi kode dan Postman

Fitur berada di internal/user/entity, service, repository, handler. Global auth middleware menerima token masyarakat melalui adapter user yang terpisah. Pendaftaran mengisi user_id hanya dari principal masyarakat.

Import api/postman/10_user_masyarakat.postman_collection.json dan environment lokal. Isi user_email/user_password, ambil CAPTCHA melalui request Get CAPTCHA User, buka Visualize, isi captcha_answer, lalu register. Ambil CAPTCHA baru, login, dan user_token tersimpan otomatis. Pilih tanggal_kunjungan dan layanan approved sebelum menjalankan booking. Ada request user-login dan guest terpisah untuk memeriksa kepemilikan riwayat.
