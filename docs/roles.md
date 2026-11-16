# Relasi role dan pegawai

Tabel `role` mempunyai primary key `kode` serta kolom `nama`. Data awal: `super_admin` (Super Admin), `admin_ipp` (Admin IPP), dan `operator` (Operator).

Foreign key `pegawai.role` mengarah ke `role.kode`: satu role dapat dimiliki banyak pegawai; setiap pegawai mempunyai satu role. Kode yang sudah tersimpan tetap dipakai, sehingga data akun dan aturan authorization tidak perlu dikonversi. Role yang masih digunakan pegawai tidak bisa dihapus. Kolom role pegawai juga mempunyai index.

```sql
SELECT p.id, p.nama, r.kode AS role, r.nama AS nama_role
FROM pegawai p
JOIN role r ON r.kode = p.role;
```

Migrasi 010 dapat dijalankan berulang. Reset aplikasi turut menghapus tabel role. Tidak ada endpoint pengelolaan role tambahan; role akun tetap ditentukan server berdasarkan akun pembuatnya, bukan body request.
