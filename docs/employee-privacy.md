# Penyimpanan NIP dan email pegawai

NIP pada `pegawai.nip` menggunakan AES-256-GCM dengan nonce acak dan employee ID sebagai associated data. `nip_hash` adalah HMAC untuk menolak NIP duplikat. Email pada `pegawai.email` hanya disimpan sebagai HMAC-SHA256 setelah trim dan lowercase. Password tetap bcrypt. Kunci enkripsi dan HMAC diturunkan terpisah dari `PII_MASTER_KEY`.

`PII_MASTER_KEY` sudah dibuat secara acak di `.env` lokal. Jangan mengganti atau menghapus kunci setelah migrasi: login email dan pembacaan NIP bergantung pada kunci yang sama. Simpan backup kunci terpisah dari backup database. `.env.example` hanya menyediakan placeholder. Instalasi baru dapat membuat kunci dengan `openssl rand -base64 32`.

## Aktivasi

Hentikan backend lama dengan Ctrl+C, lalu jalankan:

```sh
make migrate && make run
```

Tidak perlu reset database atau seed ulang. Migrasi 009 mengubah email dan NIP lama dalam transaksi CLI. Pengulangan migrasi tidak mengenkripsi ulang data yang sudah dikonversi. Gunakan runner Go; menjalankan file SQL 009 saja lewat DBeaver tidak melakukan konversi data.

## Kontrak API

Body registrasi dan login tetap memakai email/NIP asli; frontend tidak melakukan hashing sendiri. Respons create operator masih bisa mengembalikan email dari request saat itu. Respons profil tidak mengandung email; khusus login operator, email berasal dari input login yang sudah dinormalisasi dan diverifikasi terhadap hash database; daftar pegawai mengembalikan email null karena alamat asli tidak disimpan. Hash email tidak diekspos melalui API. Daftar pegawai milik Admin IPP tetap mendekripsi NIP untuk ditampilkan.

Data pada backup lama, log terdahulu, dan salinan database terdahulu tidak ikut berubah. Fitur pengiriman email atau pemulihan akun via email belum ditambahkan dalam perubahan ini.
