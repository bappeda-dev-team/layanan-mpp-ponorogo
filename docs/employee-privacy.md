# Penyimpanan NIP dan email pegawai

NIP pada `pegawai.nip` menggunakan AES-256-GCM dengan nonce acak dan employee ID sebagai associated data. `nip_hash` adalah HMAC untuk menolak NIP duplikat. Kolom `pegawai.email` menyimpan HMAC-SHA256 setelah trim dan lowercase untuk login dan deteksi duplikat. Migrasi 028 menambah kolom `pegawai.email_encrypted` untuk menyimpan alamat email dengan AES-256-GCM dan kunci khusus. Alamat pegawai baru disimpan saat akun dibuat. Untuk akun lama, backend menyimpannya dari email yang diberikan saat pegawai berhasil login. Password tetap bcrypt. Kunci enkripsi dan HMAC diturunkan terpisah dari `PII_MASTER_KEY`.

`PII_MASTER_KEY` sudah dibuat secara acak di `.env` lokal. Jangan mengganti atau menghapus kunci setelah migrasi: login email dan pembacaan NIP bergantung pada kunci yang sama. Simpan backup kunci terpisah dari backup database. `.env.example` hanya menyediakan placeholder. Instalasi baru dapat membuat kunci dengan `openssl rand -base64 32`.

## Aktivasi

Hentikan backend lama dengan Ctrl+C, lalu jalankan:

```sh
make migrate && make run
```

Tidak perlu reset database atau seed ulang. Migrasi 009 mengubah email dan NIP lama dalam transaksi CLI. Pengulangan migrasi tidak mengenkripsi ulang data yang sudah dikonversi. Gunakan runner Go; menjalankan file SQL 009 saja lewat DBeaver tidak melakukan konversi data.

## Kontrak API

Body registrasi dan login tetap memakai email/NIP asli. `GET /api/v1/admin/pegawai` mengembalikan nilai kolom email dan NIP apa adanya. `POST /api/v1/hash/read` menerima `{"hash":"h1:..."}` dan mengembalikan alamat email sebagai string di `data`. Super Admin dapat membaca email Admin IPP. Admin IPP dapat membaca email operator di IPP-nya. Hash di luar cakupan atau tidak ditemukan menghasilkan 404. Akun lama yang belum memiliki salinan terenkripsi menghasilkan 409 sampai pegawai berhasil login dengan emailnya.

`POST /api/v1/decrypt` menerima `{"nip":"enc1:..."}` dari daftar pegawai dan mengembalikan NIP sebagai string di `data`. Cakupan akses mengikuti daftar pegawai. Format yang salah menghasilkan 400. NIP yang tidak ditemukan dalam cakupan token menghasilkan 404.

Data pada backup lama, log terdahulu, dan salinan database terdahulu tidak ikut berubah. Fitur pengiriman email atau pemulihan akun via email belum ditambahkan dalam perubahan ini.
