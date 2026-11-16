# Gerai dan IPP

Satu IPP mempunyai satu kode gerai, disimpan di `instansi_perangkat_daerah.kode_gerai` (unique). Satu gerai mempunyai banyak loket. Foreign key `(loket.kode_ipp,loket.kode_gerai)` menunjuk langsung ke pasangan kolom di master IPP.

`GET /api/v1/ipp` menyertakan `kodeGerai`. Tidak ada lagi GET/POST `/api/v1/admin/gerai`. Admin IPP tetap mengelola beberapa loket menggunakan GET/POST `/api/v1/admin/loket`; kode gerai wajib sesuai master IPP pemilik.

Migrasi 011 memindahkan kode gerai ke master IPP dan mengalihkan FK loket. Data tabel lama dipertahankan utuh dalam `gerai_legacy` sebagai arsip pemulihan, tidak dipakai aplikasi. Konflik beberapa kode gerai pada satu IPP menghentikan migrasi, bukan memilih atau menghapus data otomatis. Jalankan lewat runner Go, bukan SQL 011 langsung, karena runner juga mengarsipkan tabel dan menangani migrasi berulang.
