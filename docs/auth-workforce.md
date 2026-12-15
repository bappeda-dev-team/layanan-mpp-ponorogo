> Revisi seed: `make seed`/`make reset` kini membuat master IPP dan satu Super Admin dari SEED_SUPERADMIN_EMAIL/PASSWORD. Tidak membuat Admin IPP atau operator. Akun existing tetap dipertahankan; bagian dummy akun di bawah adalah riwayat implementasi sebelumnya.

> Revisi: POST /api/v1/admin/pegawai kini juga menerima Bearer Super Admin untuk membuat Admin IPP. Body: nama, email, password, nip (opsional), kode_ipp (wajib untuk Super Admin). Role ditentukan server, field role ditolak. Admin IPP tetap membuat operator tanpa kode_ipp. Satu Admin IPP aktif per IPP; duplikat 409. Respons tanpa id/kodeIpp, menggunakan namaIpp. Endpoint workforce lainnya tetap khusus Admin IPP.

# Autentikasi, otorisasi, pengajuan katalog, dan absensi

Implementasi mengikuti kesepakatan 14 November 2026. Satu API login; role dari akun. Admin IPP bukan Admin OPD. Seluruh response tetap statusCode, success, message, data dan key camelCase; body input tetap snake_case. Backend ini masih development-only seperti sebelumnya.

## Menjalankan

```sh
make migrate
make seed
make run
```

Migration 007 menambah revision/status_verifikasi paket dan pengajuan; 008 menambah akun, session, gerai/loket, shift, penugasan, absensi. Tidak membuat ulang tabel pendaftaran yang sebelumnya diminta dihapus. Akun dibuat oleh tahap Go pada `make seed` setelah seed SQL, dalam transaksi yang sama. Jangan menjalankan hanya SQL seed bila ingin membuat akun juga.

Password dummy lokal tersedia di `.env`:
- DUMMY_SUPERADMIN_PASSWORD: password Super Admin.
- DUMMY_ADMIN_IPP_PASSWORD: password seluruh Admin IPP dummy.

Nilai acak dibuat di .env lokal saat implementasi, tidak disalin ke .env.example, dokumentasi, log, atau Postman. Di checkout baru isi dua variable tersebut sendiri, 1–72 byte, tanpa kewajiban kombinasi huruf/angka/simbol. Akun/password yang sudah ada tidak direset oleh seed ulang. Tidak ada akun operator otomatis; registrasikan melalui Admin IPP.

| Role | Email dummy |
|---|---|
| Super Admin | superadmin@mpp.local |
| Admin Dukcapil | admin.2.12.01@mpp.local |
| Admin ATR/BPN | admin.2.10.01@mpp.local |
| Admin Samsat | admin.5.02.01@mpp.local |
| Admin Imigrasi | admin.1.00.04@mpp.local |
| Admin DPMPTSP | admin.dpmptsp@mpp.local |

Jika database menyimpan IPP lama tambahan, seed juga membuat satu Admin IPP untuk setiap kode tersebut dengan pola admin.<kode_ipp>@mpp.local. Partial unique index memastikan satu Admin IPP aktif per IPP. Super Admin/Admin IPP dibuat melalui bootstrap development, bukan endpoint registrasi operator.

## Login dan akses

POST /api/v1/auth/login (tambahkan Authorization Basic memakai BASIC_AUTH_USERNAME/BASIC_AUTH_PASSWORD; lihat docs/basic-auth-swagger.md):
```json
{"email":"admin.dpmptsp@mpp.local","password":"PASSWORD_DARI_ENV_LOKAL"}
```
Response data berisi accessToken, tokenType=Bearer, expiresAt dan user (id/nama/email/role/kodeIpp). Operator juga memperoleh penugasanId, loketId, nomorLoket dan jamMasuk. Admin tidak memperoleh loket. Gunakan `Authorization: Bearer <accessToken>` pada request berikutnya.

Token merupakan opaque random 256-bit, bukan JWT; hanya hash SHA-256 token disimpan di PostgreSQL. Session berlaku 12 jam dan langsung dicabut saat logout. Role, IPP, dan status akun dibaca dari DB pada setiap request. Password memakai bcrypt; referensi API: https://pkg.go.dev/golang.org/x/crypto/bcrypt. Cookie/Redis tidak diperlukan. CORS menerima Authorization; proxy client-IP tidak dipercaya secara default.

GET /auth/me melihat profil session. GET /operator/context hanya untuk role operator dan selalu mengecek penugasan serta hari/jam sekarang. Admin tetap 403 meskipun token valid. Kode loket tidak bisa dipilih dari body login. GET publik tetap tersedia tanpa token; token salah/expired menghasilkan 401, bukan diam-diam menjadi tamu.

Login dibatasi per IP+email: salah password ke-3 memicu 429 dan jeda 5 menit. Tiga login sukses tetap 200, lalu login berikutnya 429 selama 5 menit. Login berhasil mereset counter gagal, dan berakhirnya cooldown mereset kedua counter. Lihat docs/login-cooldown.md. Credential salah/nonaktif menghasilkan 401 generik. Role salah 403; resource IPP lain umumnya 404; kode_ipp body yang menargetkan IPP lain 403. Tidak ada self-register. Super Admin membuat Admin IPP melalui POST pegawai, sedangkan Admin IPP membuat operator.

## Pegawai, loket, shift, penugasan

`GET /api/v1/admin/pegawai` menampilkan akun ber-role `admin_ipp` dari semua IPP untuk Super Admin, dan akun ber-role `operator` dari IPP sendiri untuk Admin IPP. Endpoint gerai, loket, shift, penugasan, dan absensi tetap memerlukan Admin IPP milik sendiri.

- POST /admin/pegawai: nama, email, password, nip opsional. Server memaksakan role=operator dan kode_ipp dari session. Field role/kode_ipp dari body ditolak. GET untuk list operator IPP sendiri, tanpa password/hash.
- POST /admin/gerai: kode_gerai, nama. Seed menyediakan gerai berdasarkan kode gerai jenis yang ada.
- POST /admin/loket menerima `nomor_loket`. Nomor unik per IPP. Kode gerai diambil dari master IPP Admin IPP.
- POST /admin/shift: nama, jam_mulai, jam_selesai (HH:MM). Jam sama ditolak; shift lintas tengah malam didukung.
- POST /admin/penugasan: pegawai_id, loket_id, shift_id, hari berupa array nama hari (contoh `["Senin","Rabu"]`), tanpa tanggal. Semua harus aktif dan milik IPP sendiri. Pegawai harus Operator. Penugasan menyimpan aturan mingguan. Saat login, sistem membuat occurrence bertanggal (Asia/Jakarta) untuk absensi minggu tersebut. Jam shift yang melewati tengah malam berakhir tanggal berikutnya.
- GET list endpoint yang sama; GET /admin/absensi dan GET /admin/penugasan menerima tanggal opsional. Maksimal 200 row per request; filter tanggal penugasan memilih hari dalam minggu. Belum ada UI/export laporan.
- `GET /admin/penugasan` mengembalikan `isActive: true` jika operator memiliki sesi login yang masih berlaku untuk penugasan tersebut. Sebelum login, setelah logout, atau saat sesi kedaluwarsa, nilainya `false`.

Assignment mengunci row pegawai lalu loket, mengecek overlap, lalu insert satu transaksi. Dua penugasan berbarengan yang berebut pegawai/loket tidak dapat lolos bersamaan melalui API. Rentang waktu [mulai, selesai): dua shift yang berbatasan tepat di akhir/awal boleh berdampingan. Scope juga dijamin composite foreign keys. Belum ada endpoint pemindahan/cancel penugasan atau perubahan master pegawai/shift; tahap ini mencakup add/list yang diperlukan alur login.

## Absensi operator

Login benar saja tidak cukup. Harus ada tepat satu penugasan aktif dan loket/shift aktif, mulai <= sekarang < selesai. Di luar shift login 403, tanpa membuat absensi/session baru. Admin tidak dibatasi shift dan tidak membuat absensi loket.

Login pertama meng-upsert absensi dengan UNIQUE(penugasan_id) dalam transaksi yang sama dengan pembuatan session. Login ulang mempertahankan jamMasuk pertama, mengosongkan jamPulang jika kembali bekerja, dan menyimpan histori session. Untuk menghindari dua session operasional bersamaan, login operator baru menggantikan token operator sebelumnya; penggantian token bukan logout absensi. Admin boleh memiliki session administrasi terpisah.

POST /auth/logout mencabut session dan mencatat jamPulang aktual bagi operator. Logout tetap boleh setelah shift berakhir selama session 12 jam masih valid. Endpoint operasional tetap ditolak setelah shift. Tutup browser/putus koneksi/expiry tidak mengarang jam keluar: jamPulang null, status rekap belum_logout. Tidak tersedia koreksi absensi manual/otomatis dalam tahap ini.

Rekap /admin/absensi memuat nama pegawai, tanggal, penugasan, shift, loket/nomor, jamMasuk pertama, jamPulang logout terakhir dan jumlahSesi. Histori auth_sessions menyimpan waktu login, expiry, revoke/logout dan alasan berakhir. JamMasuk–jamPulang adalah rentang kehadiran, bukan perhitungan durasi kerja bersih/jeda atau lembur. Kalkulasi tersebut belum diminta.

## SOP pengajuan satu paket katalog

1. Admin IPP melengkapi jenis, jadwal, layanan, persyaratan dan standar.
2. Perubahan jenis, kuota, catatan, jadwal, layanan, persyaratan, dan standar ditolak dengan HTTP 409 selama revisi sedang menunggu keputusan Super Admin. Di luar masa verifikasi, perubahan menambah revision, mengembalikan paket ke draft, dan menyembunyikannya dari publik sampai disetujui kembali.
3. POST /jenis-layanan/:id/submit adalah tombol pengajuan terpisah. Paket harus memiliki jadwal dan minimal satu layanan aktif; layanan aktif harus mempunyai persyaratan dan standar object tidak kosong. Seed standar ringkas KTP tetap didukung, begitu pula standar 14 komponen PDF. Kelengkapan substantif diperiksa Super Admin.
4. Pengajuan menyimpan snapshot immutable seluruh jenis, jadwal, dan layanan beserta revision/submittedBy/submittedAt. Revisi yang sama tidak boleh diajukan dua kali. Setelah reject, edit dahulu sebelum resubmit.
5. GET /admin/katalog: pengelola melihat semua status; Admin IPP miliknya saja, Super Admin semua. GET /admin/pengajuan menyertakan snapshot, revision, status dan catatan historis (200 terakhir).
6. Hanya Super Admin boleh POST /admin/pengajuan/:id/approve atau /reject. Body `{"catatan":"..."}`; reject wajib alasan nonblank, approve boleh kosong `{}`. Review mengunci jenis kemudian pengajuan, memeriksa revision dan status pending. Revisi yang berubah/deleted/superseded atau keputusan ganda menghasilkan 409.
7. Approved mempublikasikan seluruh paket. Rejected tetap tersembunyi dan menyimpan catatan. Pengeditan kemudian membutuhkan pengajuan baru; versi lama tidak dibiarkan tetap tampil karena pengguna meminta paket disembunyikan saat revisi.

Status buka/tutup jenis berdasarkan jadwal tetap terpisah dari statusVerifikasi. Approved tidak berarti sekarang sedang buka. Katalog publik hanya memuat approved dan layanan is_aktif; pengelola dengan token dapat melihat draft/pending/rejected IPP sendiri. Publik tidak dapat mengakses standar/jadwal melalui ID langsung untuk melewati approval. GET IPP tetap direktori publik meskipun layanannya belum approved.

Data dummy lama diberi status_verifikasi=pending saat migration pertama; tidak otomatis approved. Sebelum ada tindakan submit, belum ada record pengajuan yang bisa diputus Super Admin. Seed MPP Digital siap diajukan; seed jenis lain yang standarnya masih {} harus dilengkapi dahulu. Seed ulang tidak menghapus draft, tidak mereset keputusan approved, dan tidak mengaktifkan row soft-deleted. Direct SQL di DBeaver tidak mengikuti revision/approval guard; perubahan bisnis lakukan melalui API.

POST /layanan menambah layanan draft; PUT /layanan/:id mengganti isinya; DELETE soft-delete. Body berisi jenis_id, layanan, deskripsi, estimasi_durasi, persyaratan object, standar_pelayanan object, is_aktif. Draft boleh belum lengkap; submit memeriksa kelengkapan. Pindah jenis melalui update ditolak. API jenis/jadwal/standar sebelumnya kini wajib token Admin IPP dan scope owner.

## Postman dan batas tahap ini

Import api/mpp-auth-workforce.postman_collection.json (27 request) dan environment MPP Local. Isi admin_password dari DUMMY_ADMIN_IPP_PASSWORD dan super_password dari DUMMY_SUPERADMIN_PASSWORD secara lokal. Jangan ekspor environment yang sudah berisi credential/token. Default Admin DPMPTSP. Jalankan berurutan; collection membuat operator/loket/shift/jenis uji baru, menyimpan token otomatis dan mendemonstrasikan reject→revisi→approve→edit→tersembunyi. Request terakhir sengaja menyembunyikan paket; berhenti setelah request 25 bila ingin tetap published. Jam shift dibuat sekitar waktu sekarang WIB agar login operator dapat dicoba; login di luar shift sengaja 403.

Collection lama memerlukan admin_token untuk mutation; login melalui collection baru dan pilih environment yang sama. Public GET seed sekarang bisa [] karena menunggu verifikasi—bukan seed hilang.

Cakupan belum termasuk pelayanan antrean, check-in, perangkat kios, notifikasi email/WA, reset password/OTP, refresh token, koreksi absensi, export laporan, atau deployment production. Pendaftaran/barcode prototype tetap membutuhkan tabel lama yang migration-nya sudah dihapus atas permintaan pengguna; tidak dibangun ulang dalam pekerjaan ini. Tidak ada integrasi eksternal yang dipanggil.

Tes integrasi: TEST_DATABASE_URL pada PostgreSQL; schema mpp_test_* sementara dibuat/dihapus oleh tes. Membuktikan role/scope, absensi idempotent termasuk login paralel, overlap assignment, shift lintas hari, reject beralasan, publication gating, invalidasi revisi serta race edit/approve. `go test ./...` tanpa TEST_DATABASE_URL melewati tes DB; jalankan pemeriksaan nyata untuk klaim integrasi.

Revisi Basic Auth aplikasi: login dan Swagger memakai credential Basic tersendiri, tidak menggantikan Bearer/role pegawai. Username mallpelayananpublikpng; password lokal di BASIC_AUTH_PASSWORD. Lihat docs/basic-auth-swagger.md.

## Validasi shift

Nama shift unik per grup hari dalam satu IPP, tanpa membedakan kapital atau spasi di awal/akhir. Shift lama tanpa grup memiliki cakupan nama tersendiri per IPP. Rentang shift pada IPP yang sama tidak boleh bertumpang tindih pada jadwal mingguannya, termasuk lintas tengah malam. Rentang menggunakan [mulai, selesai), sehingga 08:00–11:00 boleh dilanjutkan 11:00–14:00. Berlaku juga terhadap shift nonaktif yang masih tersimpan. API mengembalikan 409 dengan pesan nama duplikat atau jam bentrok. Pembuatan shift diserialisasi dengan row lock master IPP agar dua request tidak lolos bersamaan. Pemeriksaan bentrok waktu berada di repository aplikasi; index database migration 012 melindungi keunikan nama. Data lama harus dirapikan sebelum index unik dapat diterapkan.

## Respons login operator

User login operator berisi id, email, nip, nama, role, kodeIpp, ipp, shift, tanggal, mulai, selesai. Email dari input login yang telah diverifikasi, bukan hasil pembalikan hash. NIP didekripsi dalam transaksi login, atau null jika tidak diisi. Detail IPP dan shift dibaca dari database sesuai penugasan aktif. Tanggal adalah tanggal mulai penugasan, termasuk login setelah tengah malam pada shift malam. expiresAt, jamMasuk, mulai dan selesai ditampilkan WIB (+07:00). Login Admin/Super Admin serta profil tetap memakai respons sebelumnya. Tidak ada perubahan penyimpanan email/NIP.

## Verifikasi jenis dengan body

PUT /api/v1/jenis-layanan/verifikasi hanya Super Admin. Body {"id":"ID_JENIS_LAYANAN","status_verifikasi":"approved"} atau {"id":"ID_JENIS_LAYANAN","status_verifikasi":"rejected","catatan":"Alasan"}. id bukan ID pengajuan. Paket harus sudah disubmit Admin IPP; keputusan berlaku untuk seluruh isi pada pengajuan pending revisi terbaru. API approve/reject berdasarkan ID pengajuan yang lama tetap tersedia untuk kompatibilitas. Catatan create jenis bersifat opsional. GET jadwal terpisah dihapus beserta method repository pembacanya; PUT jadwal tetap tersedia. Baca jadwal melalui detail/list jenis. GET pada URL jadwal sekarang 405 karena hanya PUT yang tersedia.

GET /api/v1/admin/pengajuan/verifikasi khusus Super Admin mendukung filter opsional `status` (`draft`, `pending`, `approved`, atau `rejected`) dan `kode_ipp`. Default `pending` menampilkan pengajuan revisi terbaru yang siap diverifikasi. Nama jenis dan kuota harian diambil dari snapshot pengajuan jika tersedia. `submittedAt` ditampilkan dalam WIB, atau `null` jika revisi tersebut tidak memiliki pengajuan. Gunakan `jenisLayananId` sebagai ID pada body PUT verifikasi.

CAPTCHA empat karakter sekarang wajib untuk semua login. Ambil melalui GET /api/v1/auth/captcha dengan Basic Auth, kemudian kirim captcha_id/captcha_answer bersama email/password. Lihat docs/login-captcha.md.
