# Batas login: tiga percobaan dan jeda lima menit

Pembatasan berlaku per kombinasi IP klien dan email ternormalisasi, dengan kunci hash dalam Redis. Sesi dan absensi tetap PostgreSQL.

- Password salah pertama dan kedua: 401.
- Password salah ketiga: 429 dan jeda 5 menit.
- Login berhasil pertama, kedua, dan ketiga: 200. Setelah sukses ketiga, percobaan login berikutnya ditolak 429 selama 5 menit.
- Pesan 429 persis: `Terlalu banyak percobaan login, coba setelah 5 menit`.
- Request selama blokir tidak menaikkan counter dan tidak memperpanjang blokir.
- Setelah jeda habis, kedua counter dimulai ulang. Login berhasil juga mereset hitungan password salah, tetapi menambah counter sukses.

Hitungan sukses berlaku sejak reset cooldown terakhir; kegagalan password tidak menghapus counter sukses. Counter tidak otomatis direset karena logout. Setelah token diterbitkan, sesi tetap mengikuti TTL normal; pemblokiran login baru tidak mencabut sesi yang sudah valid.

Header Retry-After dan data.retryAfterSeconds menunjukkan sisa detik. Basic Auth yang salah tetap 401, sebelum pengecekan akun. Operator dengan password benar tetapi di luar shift tetap 403 dan tidak dihitung sebagai sukses atau salah password.

Pengecekan counter sukses dilakukan dalam transaksi pembuatan sesi. Request yang mendapat 429 tidak membuat/mencabut sesi, tidak mengganti token operator sebelumnya, dan tidak mengubah absensi. Kegagalan password dan login berhasil memakai Lua dan lease Redis yang sama untuk mencegah pelampauan batas melalui request paralel.

Migrasi 014 menambahkan failure_count dan success_count. Kolom attempts lama dipertahankan untuk kompatibilitas schema, tetapi tidak digunakan sebagai counter kebijakan baru. Migrasi 013 tetap menyediakan blocked_until. Blokir lama dibatasi maksimal lima menit dari waktu pencatatannya.

Migrasi 014 diterapkan terpisah pada database lokal agar tidak menjalankan migrasi unik shift 012 yang masih tertahan data duplikat. Untuk database baru dengan data shift valid, runner migrate biasa tetap dapat digunakan.

Penyimpanan sekarang menggunakan Redis. Kolom counter PostgreSQL di atas adalah riwayat implementasi sebelumnya; counter/blokir lama diimpor satu kali saat startup. Lihat docs/redis-auth.md untuk cutover dan konsistensi transaksi.
