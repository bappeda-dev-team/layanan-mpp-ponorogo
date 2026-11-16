# CRUD jenis_layanan

> Revisi autentikasi terbaru: semua mutation katalog wajib Admin IPP pemilik; publik hanya melihat paket approved. Seed pending belum tampil publik. Lihat [auth-workforce.md](auth-workforce.md).
Jalankan `make migrate` lalu restart backend. Migration 006 hanya menambah deleted_at dan index; tidak membuat tabel pendaftaran. Endpoint tulis tetap untuk pengujian development lokal.

| Method | Endpoint | Hasil |
|---|---|---|
| GET | /api/v1/jenis-layanan | Seluruh jenis beserta jadwal, urut id, termasuk jenis tanpa layanan |
| GET | /api/v1/jenis-layanan?kode_ipp=2.12.01 | Filter kode IPP |
| GET | /api/v1/jenis-layanan/:id | Detail satu jenis |
| POST | /api/v1/jenis-layanan | Create jenis dan jadwal atomik; ID dibuat server |
| PUT | /api/v1/jenis-layanan/:id | Ganti seluruh field editable dan jadwal atomik |
| DELETE | /api/v1/jenis-layanan/:id | Soft delete; layanan dan snapshot dipertahankan |

Body POST/PUT:
```json
{
  "kode_ipp": "2.12.01",
  "kode_gerai": "G01",
  "jenis_layanan": "Jenis Uji",
  "kuota": 30,
  "catatan": null,
  "jadwal": [
    {"hari":"Senin","jam_buka":"08:00","jam_tutup":"15:00"},
    {"hari":"Rabu","jam_buka":"08:00","jam_tutup":"15:00"}
  ]
}
```

kode_ipp, kode_gerai, jenis_layanan, kuota dan jadwal wajib. Kuota minimal 0; catatan opsional/null. Gunakan jadwal=[] jika belum tersedia. ID dan status tidak boleh dikirim klien; unknown field ditolak. PUT mengganti seluruh jadwal dan mengosongkan catatan jika tidak dikirim; bukan PATCH. kode_ipp harus ada di master; pindah kode_ipp ditolak 409 bila jenis sudah memiliki layanan agar layanan tidak diam-diam berpindah instansi. Jadwal satu interval per hari unik, format HH:MM, buka sebelum tutup; lintas tengah malam tidak didukung.

Keputusan pengguna: status aktif saat hari DAN jam saat ini masuk jadwal Asia/Jakarta, selain itu nonaktif. Jam buka inklusif; jam tutup eksklusif (08:00 aktif, tepat 15:00 nonaktif). Tanpa jadwal nonaktif. Status dihitung setiap request dengan clock yang dapat diinjeksi, bukan mengandalkan nilai tersimpan yang bisa basi; tidak perlu cron. PUT jadwal terpisah juga langsung memengaruhi hasil GET jenis. Tidak ada pemaksaan batas booking/kuota produksi dari status ini.

GET all memakai envelope persis contoh: success, statusCode, message, data; tidak memakai timestamp/meta/pagination. Setiap item hanya id, jenisLayanan, kodeGerai, namaIpp, kuota, jadwal dan status. Tanpa jadwal memakai []; hasil kosong data=[]. Tidak menyertakan layanan[] atau flag teknis. Semua endpoint JSON kini memakai helper empat field yang sama; request ID berada pada header X-Request-ID. Pesan GET all: Success get N Jenis Layanan, dengan N jumlah item yang dikembalikan.

Delete menyimpan deleted_at; jenis hilang dari list/detail, layanan publik tidak ditampilkan lagi, jadwal/standar terkait tidak bisa diedit lewat endpoint. Data layanan, jadwal, dan riwayat tidak dihapus fisik. Repeat delete 404; update/detail ID yang tidak ada atau terhapus 404. Tidak ada endpoint restore. Seed ulang tidak mengaktifkan kembali row yang sudah dihapus. Master IPP belum memiliki CRUD dalam tahap ini.

Collection khusus: api/mpp-jenis-layanan.postman_collection.json. Jalankan 8 request berurutan; create menyimpan created_jenis_id otomatis, update/delete hanya memakai ID uji itu. Request terakhir diharapkan 404 setelah soft delete. Collection katalog lama tetap dapat diimpor, tes GET all sudah mengikuti envelope baru.

## Revisi filter dan camelCase

- GET /api/v1/ipp/2.12.01/jenis-layanan atau /api/v1/jenis-layanan?kodeIpp=2.12.01.
- GET /api/v1/jenis-layanan/162407/layanan atau /api/v1/layanan?jenisId=162407.
- Query lama kode_ipp/jenis_id tetap diterima. Path menggunakan kode IPP, bukan ID row instansi. Parent/filter yang tidak memiliki hasil mengembalikan data:[].
- List jenis hanya memuat id, jenisLayanan, kodeGerai, namaIpp, kuota, jadwal, status; tidak ada children layanan/flag teknis. Jadwal memakai hari, jamBuka, jamTutup.
- Semua key response data (termasuk error/validasi dan standar) menjadi camelCase. Urutan envelope: statusCode, success, message, data.
- Endpoint dan input create/update/delete tetap sama; body masih snake_case agar kompatibel. Status otomatis dan soft delete tetap sama.
- List layanan mengembalikan semua hasil filter secara default. Query pagination lama tetap opsional; data per layanan memuat persyaratan/standar/jadwal sesuai kontrak sebelumnya dengan key camelCase.

Response DTO jenis berada di internal/catalog/handler/type_response.go. namaIpp dibaca melalui join instansi_perangkat_daerah.ipp, sehingga mengikuti nilai master (contoh seed saat ini Dukcapil). kodeIpp dan catatan tetap dapat dipakai pada input/filter tetapi tidak dikirim dalam data response jenis. Serializer mempertahankan urutan field DTO. Format list, detail, create dan update memakai DTO yang sama.

## POST dengan kode IPP

Body wajib: kode_ipp, jenis_layanan, kuota, jadwal; catatan opsional. kode_ipp harus cocok dengan IPP Admin yang login; IPP lain ditolak 403. kode_gerai tidak perlu dikirim, nilainya diambil dari master IPP. IPP mempunyai banyak jenis layanan; relasinya tetap tersimpan di jenis_layanan.kode_ipp. Revisi ini khusus POST, tidak mengubah payload PUT.

## Nama unik per IPP

POST dan PUT menolak nama jenis layanan duplikat dalam IPP yang sama (409: Nama jenis layanan sudah digunakan pada IPP ini). Kapital dan spasi awal/akhir diabaikan. Nama sama di IPP berbeda diperbolehkan. Jenis yang sudah soft-delete tidak dihitung. Index unik parsial migrasi 015 dan locking IPP melindungi request bersamaan. Migrasi 015 telah diterapkan terpisah pada database lokal; tidak perlu menjalankan seluruh migration yang masih tertahan duplikat shift.
