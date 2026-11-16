# Redis untuk CAPTCHA dan pembatasan login

CAPTCHA, pembatasan penerbitannya, counter login, dan waktu blokir sekarang memakai Redis. Akun, role, sesi `auth_sessions`, dan absensi tetap PostgreSQL. API/payload tidak berubah.

## Konfigurasi dan menjalankan

`.env` lokal sudah ditambahkan:

```dotenv
REDIS_URL=redis://127.0.0.1:6379/0
REDIS_NAMESPACE=mpp:auth:v1
```

Alternatif REDIS_URL: REDIS_ADDR, REDIS_USERNAME, REDIS_PASSWORD, REDIS_DB. Jika REDIS_URL terisi, URL tersebut diprioritaskan. Gunakan `rediss://` untuk koneksi TLS sesuai deployment. Kredensial tidak dicetak ke log.

Redis lokal telah terdeteksi berjalan pada port 6379. Tidak memakai Docker. Untuk instalasi lokal lain yang belum menjalankannya, jalankan Redis yang telah terpasang:

```sh
redis-server --bind 127.0.0.1 --port 6379
# terminal lain:
make run
```

Jangan menjalankan server Redis kedua jika port itu sudah digunakan. `/ready` memeriksa PostgreSQL dan Redis. Redis tidak tersedia saat startup menghentikan aplikasi dengan pesan konfigurasi; jika gagal saat aplikasi berjalan, login/CAPTCHA mendapat 503. Tidak ada fallback ke PostgreSQL atau mode yang melewati CAPTCHA/rate limit.

## Data Redis

- CAPTCHA disimpan sebagai HMAC jawaban + expiry, TTL lima menit. Key juga mengikat hash IP klien dan ID challenge. `GETDEL` mengonsumsi challenge sekali, termasuk jawaban salah.
- Counter penerbitan CAPTCHA terpisah dari key gambar sehingga mengonsumsi challenge tidak menghapus hitungan penerbitan. Batas tetap 60 per IP per lima menit.
- Counter login memakai pasangan hash IP+email. Salah ke-3 memicu 429 selama lima menit. Tiga sukses pertama tetap 200, kemudian login berikutnya 429 selama lima menit.
- Counter sebelum mencapai batas tetap disimpan sampai reset, agar perilaku yang sudah disepakati tidak berubah. Saat blokir aktif, state mendapat TTL lima menit dan otomatis berakhir. Login sukses mereset kegagalan; logout tidak mereset sukses.
- Lua memastikan pemeriksaan dan perubahan counter atomik. Lease login acak 30 detik menserialisasi request pasangan IP/email yang sama. Lease tidak memberikan akses akun; hanya koordinasi internal dan hilang otomatis jika proses mati.
- Namespace terpisah diperlukan agar proyek lain tidak berbagi counter. Hash tag key menempatkan key yang digunakan satu skrip pada slot yang sama jika kelak digunakan pada Redis Cluster; client saat ini dikonfigurasi untuk Redis standalone.

Tidak ada jawaban CAPTCHA, email asli, password, maupun Bearer token asli pada key counter. Master key HMAC PII tetap sama, tidak perlu mengganti `.env` lain.

## Konsistensi Redis dan transaksi PostgreSQL

`auth/service.SecurityStore` adalah port untuk transient state. `auth/repository/redissecurity` mengimplementasikannya. Repository PostgreSQL tidak lagi memiliki method pembaca/penulis CAPTCHA atau limiter.

Sesi/absensi masih dibuat dalam satu transaksi PostgreSQL. Tepat sebelum commit, callback memverifikasi lease Redis dan menambahkan counter sukses. Redis gagal/lease hilang menghasilkan 503; transaksi PostgreSQL di-rollback, termasuk penggantian token operator dan perubahan absensi. Request 429 juga tidak membuat sesi atau absensi.

Jika Redis menyetujui counter tetapi commit PostgreSQL gagal, aplikasi mencoba mengembalikan counter sebelumnya dengan token lease yang sama. Pelepasan lease setelah commit tidak mengubah respons sukses menjadi 503, agar tidak ada laporan gagal setelah sesi terlanjur tersimpan. Ini bukan transaksi terdistribusi dua fase: bila PostgreSQL gagal dan Redis sekaligus tidak dapat dijangkau saat kompensasi, counter dapat sementara lebih ketat sampai blokir/reset; sistem tidak menganggap kegagalan Redis sebagai izin login. Request yang sudah sukses sebelum gangguan tidak dibatalkan.

Deploy Redis dengan kebijakan yang tidak mengevict key autentikasi dan persistence yang sesuai jika counter harus bertahan saat restart Redis. Restart/flush Redis tanpa persistence dapat menghapus transient state. Aplikasi tidak mengubah konfigurasi global Redis yang mungkin dipakai proyek lain dan tidak menjalankan FLUSHDB/FLUSHALL.

## Perpindahan dari PostgreSQL

Saat startup pertama per namespace, aplikasi mengimpor counter/blokir lama dari auth_login_limit tanpa mengubah baris SQL. Blokir yang masih berlaku dipertahankan; blokir lama maksimal lima menit. Marker cutover mencegah counter SQL yang sudah usang diimpor ulang setelah cooldown Redis berakhir. Import idempotent dan tidak menimpa key Redis yang sudah ada.

CAPTCHA PostgreSQL lama tidak dipindahkan: pengguna mengambil gambar baru setelah restart. Tabel auth_captcha/auth_login_limit tetap ada untuk riwayat dan kompatibilitas migrasi, tetapi tidak digunakan request autentikasi baru. Jangan menghapus tabel secara manual karena migrasi historis masih memilikinya. Tidak ada migration/seed baru yang diperlukan untuk perpindahan ini. Migrasi pendaftaran 016 kemudian sudah diterapkan setelah persetujuan eksplisit pengguna saat penambahan akun masyarakat; lihat docs/user-masyarakat.md.

## Pengujian

```sh
TEST_DATABASE_URL='...' TEST_REDIS_URL='redis://127.0.0.1:6379/0' go test -race ./...
```

Tes PostgreSQL memakai schema sementara. Redis memakai namespace acak per tes, dibersihkan hanya pada prefix miliknya. Tidak memakai database flush. Tes mencakup replay CAPTCHA, TTL/cooldown, request paralel, Redis mati sebelum dan saat commit, rollback absensi/sesi, kompensasi kegagalan DB, dan impor blokir lama.

Referensi implementasi: [client Go resmi](https://redis.io/docs/latest/develop/clients/go/), [GETDEL](https://redis.io/docs/latest/commands/getdel/), [skrip atomik](https://redis.io/docs/latest/develop/programmability/eval-intro/).
