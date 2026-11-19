## CAPTCHA login wajib

Semua role harus mengambil **Get CAPTCHA 4 Karakter** sebelum login. Request memakai Basic Auth aplikasi. Di Postman buka tab **Visualize**, baca gambar, lalu isi variable environment **captcha_answer**. captcha_id disimpan otomatis. Setiap login memerlukan challenge baru, termasuk setelah salah password atau ditolak shift. CAPTCHA berlaku 5 menit. Login yang masih dalam cooldown 429 ditolak sebelum memakan challenge. Tidak ada jawaban/bypass otomatis untuk Postman atau production.

# Collection utama sesuai fitur backend

Import **MPP_Fitur_Backend.postman_collection.json** untuk folder Auth, Pegawai, Shift & Penugasan, Loket, Absensi, IPP, Jenis Layanan, Layanan & Standar, dan Verifikasi Jenis Layanan. Gunakan MPP_Local.postman_environment.json. Isi login_email/login_password; satu request Login Admin & Operator juga dipakai untuk Super Admin. Login menyimpan token umum dan token per role. Basic Auth tetap memakai basic_username/basic_password dari environment.

POST Pegawai memakai token login saat ini: Super Admin harus menambahkan kode_ipp pada body untuk membuat Admin IPP; Admin IPP tidak mengirim kode_ipp dan membuat operator sendiri. Endpoint/format respons sama dengan backend. Jalankan manual, bukan Run All. Collection 01–08 di bawah tetap tersedia untuk contoh rinci dan tes negatif.

# Postman MPP — per fitur

Import seluruh file JSON di folder ini ke Postman, termasuk **MPP_Local.postman_environment.json**. Pilih environment **MPP Local — Per Fitur** pada setiap collection. Jika memakai ZIP, ekstrak dahulu; import file JSON di dalamnya, bukan ZIP langsung.

| Collection | Isi | Request |
|---|---|---:|
| 01 Authentication | Health, login Basic + akun, profil, logout, Swagger, tes Basic | 15 |
| 02 Pegawai | List dan registrasi operator oleh Admin IPP, uji role | 4 |
| 03 Gerai dan Loket | List IPP beserta kode gerai, list/tambah loket | 4 |
| 04 Shift dan Penugasan | List/tambah shift dan penugasan bertanggal | 5 |
| 05 Absensi dan Loket Operator | Login, konteks loket, logout, rekap absensi | 6 |
| 06 Jenis Layanan dan Jadwal | List/filter/detail, create, update, jadwal, soft delete, uji authorization | 11 |
| 07 Layanan dan Standar | List/filter, create, update, standar PDF bagian 3, soft delete, uji authorization | 9 |
| 08 Pengajuan dan Persetujuan | Paket pengelola, submit, review, approve/reject, cek publik, uji authorization | 13 |

Folder hanya memuat endpoint yang sudah tersedia. Pegawai/gerai/loket/shift/penugasan saat ini memiliki add/list; endpoint update/delete untuk fitur-fitur tersebut belum dibuat. Tidak ada perubahan backend dalam pemisahan collection ini.


## Authorization yang terlihat di Postman

- Collection 02/03/04/06/07/08: klik nama collection → Authorization → **Bearer Token = {{admin_token}}**.
- Request pengisian katalog memakai **Inherit auth from parent**. Hanya Admin IPP pemilik dapat membuat/mengubah/menghapus jenis, layanan, jadwal, standar dan melakukan submit.
- Collection 08, folder **Review oleh Super Admin** dan folder validasi reject: Authorization → **Bearer Token = {{super_token}}**. Request approve/reject mewarisi token Super Admin; Admin IPP tidak boleh memverifikasi.
- Collection 05 default token Operator; folder rekap memakai token Admin IPP.
- Login memakai **Basic Auth** aplikasi. Health dan GET publik tetap **No Auth** secara eksplisit. Ini tidak memberikan akses tulis.
- Folder **Bukti authorization** sengaja mengirim No Auth atau role salah, dan mengharapkan **401/403**. Login role yang diuji dahulu agar token valid untuk tes 403.
- Sebuah request dapat memiliki header Authorization otomatis dari inheritance/Bearer meskipun header tidak diketik manual. Lihat tab Authorization/Headers atau Postman Console untuk melihatnya.

Setelah memperbarui kode Go, stop proses lama lalu Run ulang; `go run` tidak otomatis memuat ulang perubahan source. Server lama di port 8080 ditemukan masih memakai binary sebelum auth dan sudah diganti dengan versi terbaru saat perbaikan ini.

Import ulang collection terbaru. Jika environment sudah berisi password/token lokal, tetap gunakan environment tersebut; tidak perlu menimpanya dengan environment kosong dari ZIP. Jalankan Login Admin/Super untuk mendapatkan token baru.

## Konfigurasi awal

Pastikan backend berjalan di base_url (default http://localhost:8080), migration dan seed sudah dijalankan.

Isi environment secara lokal:
- admin_email: default **admin.dpmptsp@mpp.local**. Gunakan admin.<kode_ipp>@mpp.local untuk IPP lain.
- admin_password: salin nilai **DUMMY_ADMIN_IPP_PASSWORD** dari `.env`.
- super_email: **superadmin@mpp.local**.
- super_password: salin nilai **DUMMY_SUPERADMIN_PASSWORD** dari `.env`.
- operator_password: contoh password khusus operator dummy yang akan dibuat (boleh diganti sebelum registrasi).

Jangan mengekspor atau membagikan environment setelah diisi password/token. File environment bawaan tidak berisi kredensial lokal. Jangan menaruh variable dengan nama sama di collection/local scope karena dapat menimpa nilai environment.

## Urutan autentikasi dan absensi

1. Collection 01 → **Login Admin IPP** dan **Login Super Admin**. Token tersimpan otomatis sebagai admin_token dan super_token. Jangan jalankan logout Admin/Super sebelum selesai menguji fitur lain.
2. Collection 03 → **List IPP + pilih gerai IPP sendiri**. kode_gerai diambil dari master IPP sesuai kode_ipp environment.
3. Collection 02 → **Tambah operator IPP sendiri**. operator_email tersimpan di environment. Respons create tidak memuat ID; jalankan List pegawai, lalu salin id operator yang dipilih ke variable pegawai_id. Role selalu operator; kode IPP berasal dari session Admin.
4. Collection 03 → **Tambah loket**. Respons create tidak menyertakan ID. Jalankan GET daftar loket, lalu salin loketId pilihan ke environment loket_id untuk penugasan.
5. Collection 04 → **Tambah shift** lalu **Tambah penugasan**. Jam contoh otomatis dimulai 5 menit sebelum sekarang hingga 1 jam setelah sekarang, zona Asia/Jakarta; tanggal mengikuti jam mulai dan mendukung lintas tengah malam. Siapkan ulang shift jika pengujian dilakukan setelah rentang waktu lewat.
6. Collection 05 → **Login Operator → Loket sesuai penugasan → Logout Operator → Rekap absensi**. Token operator tersimpan otomatis. Login hanya berhasil saat shift aktif. Relogin menggantikan token operator sebelumnya tanpa menggandakan absensi penugasan yang sama.

Semua nilai token/ID disimpan lewat pm.environment.set sehingga tersedia lintas collection. Tidak ada collection variables yang harus disalin manual.

## Urutan katalog dan persetujuan

1. Sesudah Login Admin dan List IPP, buka collection 06 → **Tambah jenis + jadwal**. Ini menyimpan jenis_id dan created_jenis_id. Default jenis_id sebelumnya mpp-digital (seed), sehingga detail seed dapat dibaca tanpa create.
2. Collection 07 → **Tambah layanan + standar PDF**. Body sudah berisi standar 14 komponen bagian 3 PDF. created_layanan_id tersimpan otomatis.
3. Collection 08 → **Submit jenis beserta isi** menggunakan token Admin. Snapshot seluruh paket dan pengajuan_id dibuat server.
4. Masih collection 08 → periksa paket/histori dengan token Super. Pilih **Approve** ATAU **Reject**. Keduanya bukan langkah yang bisa dijalankan berurutan pada pengajuan yang sama.
5. Jika rejected: perbaiki lewat collection 06/07, lalu submit ulang untuk pengajuan_id baru, baru approve/reject lagi. Revisi yang sama tidak dapat disubmit dua kali.
6. Sesudah approved, GET publik pada collection 06/07/08 akan menampilkan paket. Sebelum approved, list publik kosong dan detail publik 404. Semua perubahan jenis/isi setelahnya kembali menyembunyikan seluruh paket hingga diajukan/disetujui ulang.

Create/update/delete tetap memakai body snake_case dan respons camelCase. Status buka/tutup berasal dari jadwal; status verifikasi terpisah dan terlihat di paket pengelola.

## Memilih request saat menjalankan

Collection per fitur dirancang untuk pengujian manual atau pilihan request pada Runner, **bukan Run All seluruh collection**:
- Authentication berisi login operator yang membutuhkan penugasan serta logout yang mencabut token.
- Delete berada pada folder opsional, hanya memakai ID data uji yang dibuat. Jangan hapus jenis/layanan sebelum selesai pengujian approval.
- Approval berisi dua keputusan alternatif serta tes negatif 400/403.
- Membuat penugasan yang sama dua kali menghasilkan 409 karena overlap; jangan menganggap request tersebut sebagai update.
- Collection dengan urutan otomatis end-to-end sebelumnya tetap tersedia di `api/mpp-auth-workforce.postman_collection.json` (27 request), terpisah dari folder per fitur.

Tes bawaan memeriksa HTTP status yang diharapkan dan urutan envelope statusCode, success, message, data. Format JSON dan referensi variable sudah divalidasi; request pada collection hasil pemisahan ini belum dijalankan ulang melalui Postman/Newman.

## Basic Auth dan Swagger

Versi terbaru: **Auth v3 + Basic**. Request login memakai Basic Auth dengan basic_username=mallpelayananpublikpng dan basic_password dari BASIC_AUTH_PASSWORD di .env. API staff tetap Bearer sesuai role. Swagger: http://localhost:8080/swagger/ menggunakan username/password Basic yang sama. Tambahkan dua variable Basic pada environment Anda bila memakai environment lama; tidak perlu menghapus password/token sebelumnya. Panduan: docs/basic-auth-swagger.md di root proyek.

Respons tambah shift hanya namaIpp, namaShift, jamMulai, jamSelesai. Sesudah create, ambil ID dari GET /api/v1/admin/shift dan isi shift_id sebelum menambahkan penugasan.

Respons POST penugasan: ipp, nama, nomorLoket, shift, hari, tanggal, mulai, selesai. Hari memakai bahasa Indonesia berdasarkan tanggal mulai WIB. Tidak ada ID pada respons create; ID tetap tersedia lewat GET daftar penugasan. Body request tetap pegawai_id, loket_id, shift_id, tanggal.

GET daftar penugasan mengembalikan id, pegawaiId, nama, aktif, kodeIpp, ipp, shift, hari, tanggal, nomorLoket, mulai, selesai. Waktu menggunakan WIB (+07:00). Field loketId/shiftId/mulaiAt/selesaiAt tidak lagi disertakan pada daftar ini.


Login: salah password ke-3 mendapat 429, tunggu 5 menit. Tiga login sukses tetap 200; berikutnya 429 selama 5 menit. Header Retry-After/data.retryAfterSeconds menunjukkan sisa waktu.

POST jenis layanan wajib kode_ipp sesuai akun Admin IPP, sedangkan kode_gerai otomatis dari master IPP. Catatan opsional; jadwal tetap array wajib (boleh []).

## Jadwal, kuota, dan hari libur

Collection 09 atau folder baru pada collection utama menyediakan GET jadwal per IPP, GET cek tanggal (opsional jenis_id), CRUD hari libur Super Admin, POST pendaftaran dan pembatalan. Isi jadwal_kode_ipp, jadwal_jenis_id, jadwal_layanan_id, dan tanggal_kunjungan. Layanan harus approved. Baca docs/jadwal-availability.md. Migrasi 016 sudah diaktifkan setelah persetujuan pengguna bersama migrasi akun 018 dan relasi 019.

CAPTCHA dan counter login kini memakai Redis. Payload/Basic Auth/Bearer tidak berubah. Jika Redis tidak tersedia, request CAPTCHA/login mendapat 503; akun/sesi/absensi tetap PostgreSQL. Setelah pergantian backend ambil CAPTCHA baru.

Collection 10: akun masyarakat. Register/login menggunakan Basic Auth dan CAPTCHA baru. Isi user_email/user_password; token tersimpan sebagai user_token. Booking login menautkan riwayat; guest tidak otomatis diklaim. Lihat docs/user-masyarakat.md.

Penugasan kini mingguan: POST `/api/v1/admin/penugasan` mengirim `hari: ["Senin", "Rabu"]`, tanpa `tanggal`. Import ulang collection shift/penugasan setelah migrasi. Login operator mengikuti hari dan jam shift, termasuk lintas tengah malam. Absensi tetap per tanggal.
