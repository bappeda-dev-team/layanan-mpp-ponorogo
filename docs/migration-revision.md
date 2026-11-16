# Penyesuaian revisi migrations, 14 November 2026

> Revisi autentikasi terbaru: semua mutation katalog wajib Admin IPP pemilik; publik hanya melihat paket approved. Seed pending belum tampil publik. Lihat [auth-workforce.md](auth-workforce.md).
Struktur pengguna dipakai sebagai acuan:
- instansi_perangkat_daerah: id, kode_ipp unik, ipp, logo_img.
- jenis_layanan: relasi kode_ipp, kode_gerai, jenis_layanan, kuota, status, catatan.
- layanan: layanan, deskripsi, estimasi_durasi nullable, persyaratan JSONB object, standar_pelayanan JSONB object, is_aktif.
- jadwal_jenis_layanan: hari berupa nama teks Indonesia, jam_buka dan jam_tutup.

Perbaikan SQL: FK jenis mengacu instansi_perangkat_daerah(kode_ipp), CHECK kuota >= 0, CHECK JSON mengacu kolom masing-masing, koma/penutup CREATE dilengkapi. Estimasi_durat dinormalisasi menjadi estimasi_durasi. Jadwal memakai nama hari canonical Senin–Minggu agar tidak ada duplikasi ejaan. Kuota tetap internal, tidak mengembalikan kapasitas_dummy.

Migration 005 menjaga data skema demo sebelumnya: menyalin master ipp, rename kolom jenis/layanan, persyaratan teks menjadi {"uraian":"teks lama"}, menyalin standar dari tabel lama, dan mengonversi angka hari menjadi nama. Tabel ipp dan standar_pelayanan lama tidak dihapus. Pendaftaran dan snapshot lama tidak ditulis ulang; decoder membaca nama/jenis lama. Kolom disetujui warisan tidak dihapus tetapi query mengikuti revisi is_aktif dan status jenis='aktif'. Alur persetujuan produksi belum diimplementasikan.

Gunakan runner Go:
```sh
make migrate && make seed
make run
```

Migration membaca berkas SQL schema di root secara berurutan, seed dari seeds/*.sql; setiap perintah satu transaksi. Khusus 005, Go memeriksa metadata untuk memilih blok SQL yang perlu dijalankan dalam transaksi yang sama. Jangan menjalankan seluruh file 005 langsung melalui psql/SQL Editor. Pendekatan ini juga tidak membutuhkan PL/pgSQL; instalasi Postgres.app lokal saat pengujian memiliki library PL/pgSQL yang tidak kompatibel. Belum ada ledger migration; perubahan berikutnya sebaiknya memakai file bernomor baru. Seed tidak menimpa data yang sudah diedit.

Kontrak baru:
- GET /api/v1/ipp: id, kode_ipp, ipp, logo_img.
- GET /api/v1/jenis-layanan?kode_ipp=dpmptsp: id, kode_ipp, kode_gerai, jenis_layanan, status, catatan, layanan[], jadwal[].
- GET /api/v1/layanan?jenis_id=mpp-digital: field layanan, jenis_layanan, kode_ipp, deskripsi, estimasi_durasi, is_aktif, persyaratan object, standar_pelayanan object, jadwal[].
- PUT jadwal memakai {"jadwal":[{"hari":"Senin","jam_buka":"08:00","jam_tutup":"15:00"}]}.
- PUT standar memakai body 14 komponen yang sama seperti sebelumnya; nilai persyaratan string dalam standar disinkronkan ke layanan.persyaratan sebagai object uraian.

Collection Postman dan OpenAPI telah disesuaikan. Tidak ada endpoint baru untuk mengelola master IPP/jenis/layanan. Integrasi PostgreSQL memakai schema acak mpp_test_* dan membersihkan hanya schema yang dibuatnya; tidak menerapkan migration pada schema aplikasi selama tes.

Migration pendaftaran (006) telah dihapus atas permintaan pengguna. Ini tidak menghapus tabel/data yang sudah ada. Setelah reset database, pendaftaran/barcode tidak dapat digunakan sampai skemanya disiapkan kembali; katalog, jadwal, dan standar tetap tersedia. Untuk pengujian katalog gunakan api/mpp-catalog.postman_collection.json.
