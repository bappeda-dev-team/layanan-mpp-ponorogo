# Penyimpanan NIP dan email pegawai

NIP pada `pegawai.nip` menggunakan AES-256-GCM dengan nonce acak dan employee ID sebagai associated data. `nip_hash` adalah HMAC untuk menolak NIP duplikat. Kolom `pegawai.email` menyimpan HMAC-SHA256 setelah trim dan lowercase untuk login dan deteksi duplikat. Migrasi 027 menghapus salinan alamat email terenkripsi dari database yang pernah menyimpannya. Password tetap bcrypt. Kunci enkripsi dan HMAC diturunkan terpisah dari `PII_MASTER_KEY`.

`PII_MASTER_KEY` sudah dibuat secara acak di `.env` lokal. Jangan mengganti atau menghapus kunci setelah migrasi: login email dan pembacaan NIP bergantung pada kunci yang sama. Simpan backup kunci terpisah dari backup database. `.env.example` hanya menyediakan placeholder. Instalasi baru dapat membuat kunci dengan `openssl rand -base64 32`.

## Aktivasi

Hentikan backend lama dengan Ctrl+C, lalu jalankan:

```sh
make migrate && make run
```

Tidak perlu reset database atau seed ulang. Migrasi 009 mengubah email dan NIP lama dalam transaksi CLI. Pengulangan migrasi tidak mengenkripsi ulang data yang sudah dikonversi. Gunakan runner Go; menjalankan file SQL 009 saja lewat DBeaver tidak melakukan konversi data.

## Kontrak API

Body registrasi dan login tetap memakai email/NIP asli. `GET /api/v1/admin/pegawai` mengembalikan nilai kolom email dan NIP apa adanya. `POST /api/v1/hash/read` mencocokkan hash email dalam cakupan token dan mengembalikan `data: ""` jika cocok. Hash di luar cakupan atau tidak ditemukan menghasilkan 404.

Data pada backup lama, log terdahulu, dan salinan database terdahulu tidak ikut berubah. Fitur pengiriman email atau pemulihan akun via email belum ditambahkan dalam perubahan ini.
