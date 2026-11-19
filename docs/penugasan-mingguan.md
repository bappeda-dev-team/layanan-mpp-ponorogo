# Penugasan mingguan

Jalankan `make migrate` dan restart backend. Migration 020 mengonversi tanggal lama menjadi hari mingguan dalam transaksi. Penugasan dengan pegawai/loket/shift/status yang sama digabung, harinya disatukan. Riwayat absensi dan sesi lama tetap tersimpan. Migration aman dijalankan ulang.

POST `/api/v1/admin/penugasan` tetap membutuhkan Bearer Admin IPP:

```json
{
  "pegawai_id": "ID_PEGAWAI",
  "loket_id": "ID_LOKET",
  "shift_id": "ID_SHIFT",
  "hari": ["Senin", "Rabu"]
}
```

`hari` wajib berisi 1–7 nama hari Indonesia, tanpa duplikat. `tanggal` tidak lagi diterima. Respons 201 berisi id aturan, ipp, nama, nomorLoket, shift, dan hari[]. GET penugasan menampilkan aturan mingguan beserta jamMulai/jamSelesai (HH:MM), loketId dan shiftId. Filter tanggal GET yang lama tetap tersedia dan memilih aturan sesuai hari tanggal itu.

Jadwal berulang setiap minggu tanpa batas tanggal akhir. Login operator hanya jika ada tepat satu penugasan aktif, pegawai/loket/shift aktif, dan waktu sekarang berada dalam rentang shift `[mulai, selesai)` menurut Asia/Jakarta. Shift Senin 20:00–04:00 mengizinkan login Selasa 02:00, tetapi menolak Selasa 04:00. Selasa malam ditolak jika tidak ditugaskan. Admin tidak dibatasi shift.

Absensi dipisahkan per tanggal mulai shift; login ulang dalam shift yang sama mempertahankan jam masuk pertama. Minggu berikutnya membuat absensi baru. Respons login tetap menyertakan tanggal aktual mulai shift dan timestamp WIB.

Bentrok pegawai atau loket ditolak 409, termasuk interval lintas Minggu/Senin. Seluruh array hari disimpan dalam satu transaksi. Konversi data lama tidak menghapus jadwal yang saling bertabrakan setelah dijadikan mingguan; jika ada lebih dari satu jadwal aktif saat login, login ditolak 409 agar sistem tidak memilih loket secara acak. Belum ada endpoint edit/cancel penugasan.
