# Down/reset database dummy

Hentikan backend terlebih dahulu (Ctrl+C). Perintah hanya aktif saat APP_ENV=development dan membaca DATABASE_URL dari .env. CONFIRM wajib sama persis dengan nama database pada koneksi aktual.

Menghapus seluruh tabel aplikasi MPP beserta data akun, token, katalog, loket, shift, penugasan, absensi dan pengajuan:

```sh
make migrate-down CONFIRM=layanan_mpp_ponorogo
```

Menghapus seluruh tabel aplikasi, membuat ulang schema, lalu seed dummy dan akun kembali dalam satu transaksi:

```sh
make reset CONFIRM=layanan_mpp_ponorogo
make run
```

Jika nama database di DATABASE_URL berbeda, ganti nilai CONFIRM sesuai nama tersebut. Tanpa konfirmasi atau nama tidak cocok, operasi ditolak. Password dummy untuk seed tetap dari DUMMY_*_PASSWORD di .env; Basic Auth tidak berubah karena credential-nya tidak disimpan dalam tabel.

Alternatif tanpa Make:

```sh
DB_RESET_CONFIRM=layanan_mpp_ponorogo go run ./cmd/db down
DB_RESET_CONFIRM=layanan_mpp_ponorogo go run ./cmd/db reset
```

Jangan jalankan kedua perintah alternatif berurutan kecuali memang ingin down lalu reset; biasanya cukup pilih reset untuk mulai ulang. `down` menghapus tabel saja, `reset` sekaligus migrate+seed. Operasi tidak menghapus schema maupun database, dan tidak memakai CASCADE. Bila tabel yang tidak dikenal mempunyai dependency ke tabel MPP, PostgreSQL menolak dan transaksi di-rollback. Tabel bernama lain tetap dipertahankan.

Ini down-all untuk struktur aplikasi saat ini. Runner belum memiliki version ledger/down per migration; undo migration terakhir belum tersedia. File SQL legacy bridge tetap dipakai untuk migrate biasa, tetapi reset menghapus tabel warisan ipp/standar_pelayanan/pendaftaran juga. Tabel pendaftaran tidak dibuat ulang, mengikuti keputusan sebelumnya.

Implementasi diuji pada schema PostgreSQL sementara, bukan dijalankan pada schema aplikasi pengguna.
