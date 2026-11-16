# Seed IPP dan satu Super Admin

`make seed` menjalankan SQL master IPP di migrations/seeds/001_catalog.sql, lalu membuat satu Super Admin dari SEED_SUPERADMIN_EMAIL dan SEED_SUPERADMIN_PASSWORD di .env. Target lokal: super@adminpng.com. Password hanya berada pada .env lokal; disimpan ke DB sebagai bcrypt, email HMAC. Akun existing tidak dipromosikan, tidak dihapus, dan passwordnya tidak direset oleh seed ulang.

Tidak ada seed Admin IPP/operator/user masyarakat atau data layanan, standar, jadwal, loket, shift, penugasan, pendaftaran, dan hari libur. Role adalah master sistem dari migrasi, bukan dummy akun. Reset tetap merupakan operasi penghapusan data berkonfirmasi, kemudian mengisi IPP dan Super Admin; tidak perlu reset untuk perubahan ini.

Master IPP idempotent memakai ON CONFLICT (kode_ipp) DO NOTHING. Seed akun idempotent berdasarkan hash email. Data existing tetap dipertahankan, termasuk akun Super Admin lama jika berbeda email. Tidak ada penghapusan akun lama otomatis.
