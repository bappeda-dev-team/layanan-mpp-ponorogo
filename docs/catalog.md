# Katalog, jadwal, standar pelayanan

> Revisi autentikasi terbaru: semua mutation katalog wajib Admin IPP pemilik; publik hanya melihat paket approved. Seed pending belum tampil publik. Lihat [auth-workforce.md](auth-workforce.md).
Jalankan `make migrate && make seed`, lalu restart `make run`. Tidak menghapus tabel, pendaftaran, maupun snapshot lama. Migration 001–004 mengikuti revisi master IPP, jenis, layanan dan jadwal; 005 meng-upgrade skema lama; 006 menambah soft delete jenis. Migration pendaftaran sudah dihapus. Seed berada di migrations/seeds/. Seed tidak menimpa data yang telah diedit. `make migrate` dan `make seed` sekarang menjalankan semua file sesuai kelompok, satu transaksi per perintah.

Alur Front End:
1. GET /api/v1/ipp → pilih dpmptsp.
2. GET /api/v1/jenis-layanan?kode_ipp=dpmptsp → pilih mpp-digital.
3. GET /api/v1/layanan?jenis_id=mpp-digital → pilih mpp-digital-baru atau mpp-digital-perpanjangan.
4. PUT /api/v1/jenis-layanan/mpp-digital/jadwal. Jadwal dibaca dari detail jenis layanan.
5. GET/PUT /api/v1/layanan/mpp-digital-baru/standar-pelayanan.
6. API pendaftaran/barcode hanya dapat dipakai bila tabel pendaftaran lama masih ada. Database baru atau yang di-reset hanya menyiapkan katalog; tidak membuat tabel pendaftaran.

PUT jadwal memakai body `{"jadwal":[{"hari":"Senin","jam_buka":"08:00","jam_tutup":"15:00"}]}`. Mengganti seluruh minggu, bukan append. Nama hari canonical Senin, Selasa, Rabu, Kamis, Jumat, Sabtu, Minggu, satu interval per hari, jam HH:MM, buka sebelum tutup; array kosong menghapus seluruh jadwal. ID tidak ditemukan menghasilkan 404. Validasi gagal 400 tanpa penulisan. Maksimal 7 hari unik. Jam mengacu Asia/Jakarta.

Standar disimpan langsung pada kolom JSONB layanan.standar_pelayanan; tidak lagi menulis tabel standar_pelayanan terpisah. Persyaratan pada layanan berupa objek JSON {"uraian":"..."}. PUT standar menerima objek pada `api/standar-pelayanan-dummy.json`, semua 14 komponen wajib berupa teks tidak kosong. Ini mengganti seluruh standar satu layanan dan menyinkronkan persyaratan di layanan. `sumber` opsional. Maksimal 16000 byte per komponen dan sumber 1000 byte; batas body keseluruhan 32 KiB. GET standar yang belum dibuat menghasilkan 404; di list layanan field standar_pelayanan bernilai null.

Sumber dummy adalah bagian **3. PERIZINAN NON BERUSAHA MELALUI APLIKASI MPP DIGITAL**, halaman PDF 11–13 (halaman cetak 8–10), SPP DPMPTSP Tahun 2025. Empat belas komponen mencakup enam Service Delivery dan delapan Manufacturing. Isi ditranskripsi/dinormalisasi untuk JSON, bukan kutipan tata letak PDF. Nama kontak pengaduan adalah isi dokumen 2025, bukan verifikasi pejabat/kontak terkini. Sumber PDF merupakan lampiran pengguna, tidak perlu file asli untuk menjalankan seed.

Permohonan baru dan perpanjangan adalah pemecahan dummy dari dua persyaratan dalam bagian yang sama; keduanya memakai seluruh standar identik. Jam Senin–Jumat 08:00–15:00 dan kapasitas 100 adalah contoh dummy, tidak diklaim berasal dari PDF. Standar jenis layanan lain (KTP, Samsat) tidak diisi standar perizinan kesehatan agar tidak menyesatkan. Data dummy lama dipertahankan.

Jadwal sekarang dapat disimpan dan dibaca, tetapi belum dipakai untuk menolak booking atau mengonsumsi kuota (jadwal_diaktifkan=false berarti enforcement belum aktif). Tidak ada integrasi nyata MPP Digital, SISDMK, SKP maupun tanda tangan elektronik. Deskripsi tatacara hanya menjelaskan sumber PDF.

Endpoint tulis untuk pengujian development lokal, belum menerapkan permission admin; aplikasi tetap menolak APP_ENV selain development. Sebelum publikasi wajib ada autentikasi/permission pengelola katalog. Jalur UI pemohon cukup membaca jenis dan layanan, bukan mengubah master.

Import ulang `api/mpp.postman_collection.json` (14 request) untuk contoh input lengkap dan tes respons otomatis. PUT dalam Collection Runner akan mengganti jadwal/standar contoh pada resource yang dipilih.

## Seed katalog revisi

`migrations/seeds/001_catalog.sql` mengikuti contoh pengguna: 4 IPP, 8 jenis, 16 layanan dan 18 jadwal. ID numerik disimpan sebagai text. Contoh: GET `/api/v1/jenis-layanan?kode_ipp=2.12.01`, GET `/api/v1/layanan?jenis_id=162407`, GET `/api/v1/jenis-layanan/162407` (memuat jadwal), GET `/api/v1/layanan/184526/standar-pelayanan`.

Seed 002 tetap menambah DPMPTSP/jenis MPP Digital, dua layanan dengan standar lengkap bagian 3 PDF, serta 5 jadwal. Pada database bersih totalnya 5 IPP, 9 jenis, 18 layanan, dan 23 jadwal. Data lama yang sudah ada tidak dihapus; jumlah pada database existing bisa lebih besar.

Standar KTP-el mengikuti contoh pengguna (`waktu_menit`:20, `produk`:"Perekaman biometrik KTP-el"); persyaratan memakai `dokumen` array. GET standar mengembalikan JSON tersimpan apa adanya sehingga field standar ringkas tidak hilang. PUT standar tetap memakai kontrak 14 komponen yang telah tersedia. Seed standar MPP Digital tidak diubah isinya. Seed ulang mempertahankan input yang telah diedit; pembaruan contoh KTP hanya dijalankan bila kedua object persyaratan dan standar masih kosong.

Tidak menaruh BEGIN/COMMIT dalam seed karena runner Go sudah membungkus seluruh file seed dalam satu transaksi.

GET all jenis telah direvisi menjadi jenis+kuota+jadwal tanpa layanan[]. CRUD dan aturan status otomatis: docs/jenis-layanan.md.

POST /api/v1/layanan memakai CreateServiceInput tanpa is_aktif. Field tersebut ditolak decoder ketat jika dikirim. Service menetapkan aktif=true. Approval paket jenis tetap wajib untuk publikasi; payload PUT layanan tetap mendukung is_aktif.
