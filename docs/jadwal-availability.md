# Jadwal publik, tanggal available, kuota dan hari libur

Implementasi berada di `internal/jadwal`, `internal/harilibur`, dan penguatan transaksi `internal/registration/repository/booking.go`. Semua fitur mengikuti entity/service/repository/handler.

## Endpoint

| Method | URL | Akses |
|---|---|---|
| GET | `/api/v1/jadwal?kode_ipp=2.12.01` | Publik |
| GET | `/api/v1/jadwal/available?kode_ipp=2.12.01&tanggal=2026-11-23` | Publik |
| GET | `/api/v1/jadwal/available?kode_ipp=2.12.01&tanggal=2026-11-23&jenis_id=162407` | Publik, cek satu jenis |
| GET | `/api/v1/admin/hari-libur` | Super Admin |
| POST | `/api/v1/admin/hari-libur` | Super Admin |
| PUT | `/api/v1/admin/hari-libur/{id}` | Super Admin |
| DELETE | `/api/v1/admin/hari-libur/{id}` | Super Admin, soft-delete |
| POST | `/api/v1/pendaftaran` | Publik; memvalidasi dan mengambil kuota |
| POST | `/api/v1/pendaftaran/batal` | Pemilik token barcode |

`kode_ipp` wajib pada kedua GET jadwal. `tanggal` wajib pada pengecekan, format YYYY-MM-DD. `jenis_id` opsional; bila dikirim, harus merupakan jenis publik dalam IPP yang dipilih (selain itu 404). IPP tidak ditemukan 404, query/tanggal invalid 400.

List jadwal memuat `kodeIpp`, `ipp`, dan `jenisLayanan[]`. Setiap jenis berisi id, jenisLayanan, kuota, jadwal[], layanan[]. Layanan berisi id, layanan, estimasiDurasi. Hanya paket approved, belum dihapus, dan mempunyai layanan aktif yang tampil. Membawa token Admin tidak membuka draft pada API jadwal publik ini. Jadwal tetap pola mingguan; gunakan endpoint available untuk tanggal konkret.

## Contoh cek tanggal

```json
{
  "statusCode": 200,
  "success": true,
  "message": "Success check availability",
  "data": {
    "kodeIpp": "2.12.01",
    "ipp": "Dinas Kependudukan dan Catatan Sipil",
    "tanggal": "2026-11-23",
    "hari": "Senin",
    "available": true,
    "hariLibur": [],
    "jenisLayanan": [
      {
        "id": "162407",
        "jenisLayanan": "Identitas Penduduk",
        "kuota": 30,
        "jadwal": [{"hari":"Senin","jamBuka":"08:00","jamTutup":"15:00"}],
        "layanan": [{"id":"184526","layanan":"Perekaman KTP-el","estimasiDurasi":20}],
        "kuotaTerpakai": 4,
        "sisaKuota": 26,
        "available": true,
        "alasan": "TERSEDIA"
      }
    ]
  }
}
```

Angka dan isi contoh hanya ilustrasi, bukan seed baru. `available` tingkat IPP true jika minimal satu jenis tersedia. Hasil false tetap 200 karena pengecekan berhasil.

Syarat tersedia: jenis approved, layanan aktif, tanggal tidak lewat menurut Asia/Jakarta, hari sesuai jadwal, bukan hari libur, dan sisa kuota >0. Untuk tanggal hari ini, jam saat ini harus belum mencapai jam tutup; pemesanan sebelum jam buka diperbolehkan. Alasan false: TANGGAL_SUDAH_LEWAT, HARI_LIBUR, LAYANAN_TIDAK_TERSEDIA, JAM_LAYANAN_SUDAH_TUTUP, KUOTA_HABIS, atau TIDAK_ADA_JADWAL. Jenis tanpa layanan aktif tidak tampil pada katalog publik, sehingga selector jenis tersebut menghasilkan 404.

## Perhitungan kuota

Kuota dimiliki jenis layanan dan berlaku per tanggal. Satu pendaftaran berhasil memakai satu slot untuk setiap jenis unik. Memilih dua layanan dalam jenis yang sama tetap memakai satu slot jenis tersebut. Memilih layanan dari dua jenis memakai satu slot masing-masing. Kuota terpakai dihitung dari relasi `pendaftaran_jenis` yang induknya berstatus booked; cancelled tidak dihitung. Kuota nol berarti tidak tersedia.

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
Content-Type: application/json
```

```json
{"barcode_token":"TOKEN_BARCODE_DARI_PENDAFTARAN"}
```

Token barcode bertindak sebagai bukti kepemilikan, seperti endpoint scan yang sudah ada. Tidak menerima ID pendaftaran saja. Pembatalan mengubah status menjadi cancelled dan memperbarui snapshot. Mengulang pembatalan tidak mengembalikan kuota dua kali. Scan tetap read-only dan dapat menampilkan data cancelled. Token invalid 400; token tidak ditemukan 404. Tidak ada antrean/check-in baru pada perubahan ini.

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
