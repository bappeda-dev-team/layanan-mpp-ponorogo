# Jadwal publik, tanggal available, kuota dan hari libur

Implementasi berada di `internal/jadwal`, `internal/harilibur`, dan penguatan transaksi `internal/registration/repository/booking.go`. Semua fitur mengikuti entity/service/repository/handler.

## Endpoint

| Method | URL | Akses |
|---|---|---|
| GET | `/api/v1/ipp/2.12.01/jenis-layanan?tanggal=2026-11-23` | Daftar jenis dan kuota |
| GET | `/api/v1/jadwal/available?kode_ipp=2.12.01&tanggal=2026-11-23&jenis_id=162407` | Publik, cek satu jenis |
| GET | `/api/v1/admin/hari-libur` | Super Admin |
| POST | `/api/v1/admin/hari-libur` | Super Admin |
| PUT | `/api/v1/admin/hari-libur/{id}` | Super Admin |
| DELETE | `/api/v1/admin/hari-libur/{id}` | Super Admin, soft-delete |
| POST | `/api/v1/pendaftaran` | Publik; memvalidasi dan mengambil kuota |
| POST | `/api/v1/pendaftaran/batal` | Pemilik pendaftaran atau petugas yang berwenang |

Daftar jenis mengembalikan `data[]` dengan `kuota`, `kuotaTerpakai`, dan `sisaKuota` per jenis. Gunakan `tanggal` dalam format YYYY-MM-DD untuk melihat slot pada tanggal kunjungan. Defaultnya hari ini di Asia/Jakarta.

Cek ketersediaan membutuhkan `kode_ipp`, `jenis_id`, dan `tanggal`. Respons `data` berisi `ipp`, `hari`, `tanggal`, `available`, dan `jenisLayanan`. Jika tanggal tidak tersedia, responsnya tetap HTTP 200 dengan `available: false`.

Syarat tersedia: jenis approved, layanan aktif, tanggal tidak lewat menurut Asia/Jakarta, hari sesuai jadwal, bukan hari libur, dan sisa kuota >0. Untuk tanggal hari ini, jam WIB harus berada dari jam buka (inklusif) hingga sebelum jam tutup. Untuk tanggal mendatang, jam saat ini tidak membatasi pemesanan. Alasan false: TANGGAL_SUDAH_LEWAT, HARI_LIBUR, LAYANAN_TIDAK_TERSEDIA, JAM_LAYANAN_BELUM_BUKA, JAM_LAYANAN_SUDAH_TUTUP, KUOTA_HABIS, atau TIDAK_ADA_JADWAL. Jenis tanpa layanan aktif tidak tampil pada katalog publik, sehingga selector jenis tersebut menghasilkan 404.

## Perhitungan kuota

Kuota dimiliki jenis layanan dan berlaku per tanggal. Satu pendaftaran berhasil memakai satu slot untuk setiap jenis unik. Memilih dua layanan dalam jenis yang sama tetap memakai satu slot jenis tersebut. Memilih layanan dari dua jenis memakai satu slot masing-masing. Kuota terpakai dihitung dari relasi `pendaftaran_jenis` yang induknya berstatus selain canceled; canceled tidak dihitung. Kuota nol berarti tidak tersedia.

GET available tidak menahan slot. POST pendaftaran mengecek ulang approval/revisi, layanan aktif, tanggal/jadwal, hari libur dan kuota dalam transaksi. IPP dan jenis dikunci dengan urutan tetap; dua request slot terakhir hanya dapat menghasilkan satu pendaftaran. Seluruh pilihan diterima bersama atau ditolak bersama (409); tidak ada pengambilan kuota parsial. Perubahan katalog setelah pemilihan dapat menghasilkan 409 dan pengguna harus memilih ulang.

## Hari libur

Body tambah/update:

```json
{
  "tanggal": "2026-11-23",
  "kode_ipp": null,
  "keterangan": "Libur Dummy Pengujian"
}
```

`kode_ipp` null/tidak dikirim berlaku global. Isi kode IPP untuk libur khusus IPP. Duplikat tanggal/scope ditolak 409. GET list mendukung kode_ipp dan tanggal opsional; filter IPP juga menyertakan hari libur global. Tidak ada sinkronisasi otomatis kalender nasional, jadi Super Admin perlu mengisi hari libur yang berlaku. Tidak ada tanggal libur nasional fiktif yang disisipkan ke seed.

Perubahan hari libur mengunci master IPP yang sama dengan transaksi pendaftaran. Menambah libur tidak otomatis membatalkan pendaftaran lama, tetapi menutup pendaftaran baru pada tanggal tersebut. Tanggal lama tetap dapat dikelola untuk riwayat.

## Pembatalan

```http
POST /api/v1/pendaftaran/batal
Authorization: Bearer ACCESS_TOKEN
Content-Type: application/json
```

```json
{"manual_code":"KODE_MANUAL_DARI_PENDAFTARAN"}
```

Pemilik akun dapat membatalkan pendaftarannya sendiri. Petugas IPP dapat membatalkan jika seluruh layanan berada di IPP-nya. Super Admin dapat membatalkan lintas IPP. Pembatalan mengubah status menjadi `canceled`, memperbarui snapshot, dan mengembalikan kuota. Request berulang tetap aman. Kode tidak valid menghasilkan 400. Pendaftaran yang tidak ditemukan dalam cakupan token menghasilkan 404.

## Database dan aktivasi

Migrasi **016_schedule_availability.sql** menambahkan hari_libur, mengaktifkan kembali penyimpanan pendaftaran, menambah tanggal/status, dan relasi pendaftaran_jenis. Snapshot lama dipertahankan; pendaftaran lama yang memiliki tanggal valid dan jenis yang masih dapat direlasikan dimasukkan ke perhitungan. Snapshot lama tanpa tanggal/jenis yang dapat dikenali tetap dapat discan, tetapi tidak dapat dihitung ke kuota tanggal/jenis tertentu. Tanggal lama berformat ISO tetapi tidak valid akan menghentikan migrasi, bukan dikonversi diam-diam.

Migrasi 016 kini sudah diterapkan setelah pengguna secara eksplisit menyetujui aktivasi pendaftaran dan kuota saat implementasi akun masyarakat. Migrasi 018/019 menambahkan akun serta kepemilikan pendaftaran; data lama tetap dipertahankan sebagai guest. Lihat docs/user-masyarakat.md.

## Postman

Import `api/postman/09_jadwal_kuota_hari_libur.postman_collection.json`, atau collection utama `MPP_Fitur_Backend`. Tambahkan variable dari environment terbaru tanpa menimpa password/token lama:

- jadwal_kode_ipp: contoh 2.12.01.
- jadwal_jenis_id: contoh 162407.
- jadwal_layanan_id: contoh 184526.
- tanggal_kunjungan: tanggal yang dipilih, YYYY-MM-DD.
- hari_libur_id, pendaftaran_id, barcode_token: disimpan dari respons create terkait.

Katalog harus sudah approved melalui alur submit/verifikasi. Login Super Admin untuk mengisi super_token sebelum CRUD libur. Jalankan manual: cek tanggal → tambah hari libur → cek false → hapus libur → daftar → cek kuota berkurang → batal → cek kuota kembali. Jangan Run All karena tambah libur dan pendaftaran pada tanggal sama merupakan skenario alternatif.

GET `/api/v1/jadwal` tidak memerlukan Basic Auth atau Bearer token. Header Authorization yang ikut terkirim diabaikan pada endpoint ini. Di Postman pilih No Auth.
