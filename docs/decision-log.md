# Keputusan dan batas implementasi

13 November 2026 — pengguna mengonfirmasi: scan hanya membaca data, data dummy disimpan PostgreSQL, hasil berupa API untuk Front End dan Postman. Tidak ada halaman UI.

Implementasi development: katalog seed tiga jenis/dua IPP, pendaftaran baru, token barcode CODE_128, PNG barcode, scan read-only. Scan berulang tidak membuat nomor atau mengubah data. Snapshot menyimpan identitas dan layanan. Token disimpan hash SHA-256; token asli hanya dikembalikan saat create. Endpoint gambar memerlukan token yang dipegang klien. Token tidak dimasukkan URL/log. Barcode adalah akses bearer untuk data dummy saja, bukan mekanisme otorisasi data produksi.

Kebijakan belum diputuskan: D04–D10, identitas guest dan pembuktian kepemilikan. Karena itu reservasi kuota, penggabungan, idempotensi booking produksi, jadwal operasional dan check-in belum aktif. Kapasitas dummy bukan sisa kuota real-time. Create selalu membuat pendaftaran demo baru; bukan implementasi create-or-merge produksi. Tanggal kunjungan wajib format YYYY-MM-DD dan tidak lampau Asia/Jakarta; tidak ada horizon maksimum pada demo. Jadwal kosong secara eksplisit, bukan layanan buka setiap hari. Jangan menggunakan data pribadi asli. APP_ENV selain development ditolak.

Skema saat ini adalah skema demo terbatas (snapshot JSONB), bukan keseluruhan ERD fisik 32 tabel. Model/domain bebas Gin/sqlx, application memakai repository port, infrastructure menggunakan sqlx dan transaksi bertimeout. Katalog hanya dibaca oleh alur pendaftaran ini; modul catalog tersendiri disiapkan ketika ada lifecycle master. Migration bernomor diterapkan manual melalui Makefile, dapat diulang; belum ada migration runner/version ledger.

Belum ada autentikasi petugas/perangkat, rate limit terdistribusi, outbox maupun integrasi eksternal; server default hanya bind localhost. Semua ini harus ditambahkan sebelum memakai data nyata atau mempublikasikan layanan. API tidak mengklaim siap produksi.

Revisi katalog: pengguna meminta pemilihan jenis/layanan, input jadwal dan standar memakai bagian 3 SPP DPMPTSP 2025. Ditambahkan modul catalog domain/application/infrastructure/transport, PUT jadwal per jenis dan PUT standar 14 komponen per layanan. PDF 11–13 dibaca. Dua variasi dummy baru/perpanjangan memiliki standar identik; jam/kapasitas contoh dilabeli dummy. Jadwal tidak otomatis mengaktifkan kebijakan booking. Lihat docs/catalog.md.

14 November 2026 — kapasitas_dummy dihapus dari kontrak JSON layanan/jenis dan snapshot baru. Kapasitas internal database tetap dipertahankan untuk rancangan kuota. Parameter eksplisit page/limit dihapus dari contoh URL collection Postman; dukungan pagination opsional di backend tetap tersedia. Seed standar bagian 3 PDF dan jadwal dummy MPP Digital dijalankan ulang tanpa menimpa input yang sudah ada.

14 November 2026 — revisi migrations pengguna dijadikan acuan struktur. FK dan sintaks SQL diperbaiki; IPP memakai instansi_perangkat_daerah/kode_ipp, nama field layanan/jenis sesuai revisi, standar di JSONB layanan, persyaratan object, hari teks canonical. Migration bridge tidak menghapus histori atau tabel warisan. Seed dipisah ke migrations/seeds. Filter API menjadi kode_ipp dan body hari menjadi nama hari. Rincian: docs/migration-revision.md.

14 November 2026 — pengguna meminta penghapusan migration create_pendaftaran_table. File 006 dihapus; tabel/data yang sudah ada tidak dihapus otomatis. Database bersih hanya mendukung katalog/jadwal/standar. Tes repository barcode memakai fixture terisolasi, bukan migration produksi.

14 November 2026 — seed katalog diganti mengikuti SQL pengguna (4 IPP, 8 jenis, 16 layanan, 18 jadwal, standar ringkas KTP-el). Seed 002 MPP Digital tetap memakai PDF bagian 3 dan dilengkapi master dependensinya sendiri. GET standar membaca JSON asli agar format ringkas dan standar 14 komponen sama-sama terbaca. Seed tidak membersihkan data lama dan tidak menimpa edit.

14 November 2026 — pengguna meminta CRUD jenis dan GET all tanpa detail layanan, dengan kuota dan jadwal. Pengguna mengonfirmasi status aktif berdasarkan hari DAN jam saat ini Asia/Jakarta. Status server-owned, jam buka inklusif/tutup eksklusif, dihitung saat request. GET all tanpa timestamp/meta sesuai contoh. Master yang direferensikan memakai soft delete (deleted_at), tidak menghapus layanan atau snapshot. POST/PUT mewajibkan array jadwal agar perubahan atomik; PUT full replacement. Lihat docs/jenis-layanan.md.

14 November 2026 — seluruh respons JSON diseragamkan menjadi success/statusCode/message/data, termasuk data:null pada error tanpa detail. Helper apiresponse dipakai di handler; GET all jenis memakai GetAll dan pesan jumlah aktual Success get N Jenis Layanan. Timestamp/errors/meta dihapus dari top-level; metadata pagination lama dipindah ke header agar array data tidak berubah. Contoh dan Postman diperbarui.

14 November 2026 — pengguna meminta list jenis berdasarkan IPP (tanpa children kecuali jadwal), list layanan berdasarkan jenis, envelope statusCode sebelum success, dan seluruh key data camelCase. Ditambahkan path filter eksplisit dan alias query camelCase tanpa memutus query lama. Serializer response melakukan transformasi pada batas HTTP; request CRUD dan seed/database tidak diubah. List layanan default tidak lagi terpotong 20 item.

14 November 2026 — response jenis mengikuti contoh pengguna: id, jenisLayanan, kodeGerai, namaIpp, kuota, jadwal, status. Ditambahkan DTO transport agar field input/database tidak ikut bocor. namaIpp berasal dari join master; create/update membaca ulang hasil agar nama terisi. Serializer camelCase menjaga urutan field. Message selalu menghitung jumlah data nyata; index.json satu item memakai jumlah 1.

14 November 2026 — keputusan identitas/workforce/katalog terkonfirmasi:
- Istilah Admin IPP. Satu API login membedakan Super Admin/Admin IPP/Operator dari akun server. Admin tidak dibatasi shift dan tidak boleh operasional loket; hanya Operator.
- Hanya Admin IPP mendaftarkan operator IPP sendiri; tidak dapat membuat Super/Admin. Dummy satu Super Admin dan satu Admin IPP per IPP.
- Approval satu paket jenis dan seluruh isinya, tombol submit terpisah. Hanya Super Admin approve/reject, reject wajib catatan. Semua perubahan mengharuskan pengajuan ulang dan langsung menyembunyikan paket publik. Seed lama menunggu verifikasi.
- Login operator hanya penugasan shift aktif, mencatat satu absensi per penugasan/loket. Logout mencatat jam pulang. Relogin satu rekap, jam masuk pertama/logout terakhir, histori sesi dipertahankan. Browser ditutup/expiry tanpa logout tidak mengarang jam pulang.
- Detail teknis: opaque session revocable (12 jam), hash password bcrypt, token hash; login operator baru menggantikan sesi operator sebelumnya tanpa menandainya sebagai logout. Shift bertanggal mendukung lintas tengah malam, overlap ditolak melalui row lock. Revisi pengajuan dilock bersama jenis agar approval tidak memublikasikan perubahan yang tidak diperiksa.
- Lihat docs/auth-workforce.md untuk endpoint, credentials lokal, batas development, dan pengujian.

14 November 2026 — perbaikan keterlihatan Authorization Postman: Bearer Admin pada collection, Bearer Super pada folder review, inheritance pada request, No Auth hanya publik/login/tes negatif. Ditambahkan matriks HTTP 401/403 seluruh mutation katalog. Server lokal ditemukan masih menjalankan binary 11:34 sebelum fitur auth; proses diverifikasi milik proyek dan diganti dengan build terkini.

14 November 2026 — pengguna meminta Basic Auth dan Swagger dengan username mallpelayananpublikpng. Basic gate diterapkan pada API login dan semua asset/spec Swagger. Password acak di .env, contoh/export tetap placeholder. Basic tidak memberikan role; registrasi pegawai dan mutation katalog tetap Bearer+Admin IPP, verifikasi tetap Super Admin. Swagger UI 5.34.1 lokal, OpenAPI tertanam, pengujian UI memakai server origin relatif.
