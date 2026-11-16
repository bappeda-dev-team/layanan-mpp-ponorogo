# Prompt Codex untuk Backend Sistem Antrean MPP

Salin seluruh instruksi berikut ke Codex di repository proyek. Sertakan Word revisi 2.1 dan ERD revisi 2.1. Jika file tidak dapat dibaca, sebutkan file yang belum tersedia; jangan mengaku sudah membacanya.

## Peran dan tujuan

Bertindak sebagai senior backend engineer dan DDD practitioner. Bangun backend Sistem Antrean Mal Pelayanan Publik Kabupaten Ponorogo dari nol. Gunakan Go, Gin, PostgreSQL, dan github.com/jmoiron/sqlx. Jangan gunakan GORM atau ORM pengganti. Gunakan SQL eksplisit dan migration SQL berversi. Hasil harus dapat dijalankan lokal, diuji, dipahami, dan dikembangkan oleh tim.

Baca AGENTS.md dan keadaan repository terlebih dahulu. Jangan menimpa perubahan pengguna. Prioritas kebutuhan: keputusan pengguna terbaru > keputusan terkonfirmasi dalam dokumen revisi 2.1 > aturan dokumen v1.4 yang tidak bertentangan > gambar ERD lama. ERD v2.1 adalah rancangan logis; kolom serta constraint fisik harus diturunkan dengan teliti. Usulan dan keputusan terbuka bukan aturan yang telah disetujui.

## Keputusan yang sudah ditetapkan

1. Kuota dan jadwal mengikuti jenis_layanan. Layanan adalah rincian di bawah jenis_layanan. Jangan membuat kuota mandiri per layanan. Kuota tepat satu unit per jenis unik per pendaftaran; CHECK unit_kuota = 1.
2. Satu pemohon boleh memilih lebih dari satu jenis_layanan pada IPP yang sama. Satu pendaftaran boleh memuat beberapa layanan dan beberapa IPP pada satu tanggal, tanpa pemilihan jam.
3. Pendaftaran web berhasil menghasilkan satu barcode untuk seluruh pendaftaran. Kuota terpakai saat booking berhasil; nomor antrean belum diterbitkan.
4. Satu nomor antrean per IPP per pendaftaran diterbitkan saat check-in. Beberapa jenis/layanan dalam satu IPP tetap satu nomor. Urutan nomor berdasarkan check-in per IPP per tanggal, bukan urutan booking. Permintaan tambahan dari pemohon yang sama pada IPP/tanggal yang sama digabung ke pendaftaran pertama selama antrean IPP belum pernah dipanggil (booked/check_in dan called_at NULL). Pertahankan barcode dan nomor yang sudah terbit; sebelum check-in jangan menerbitkan nomor. Tolak layanan yang sudah terdaftar. Jenis yang sama tidak memakai kuota tambahan; jenis baru memakai satu unit kuota jenis itu. Setelah pernah dipanggil, tolak penambahan pada antrean tersebut.
5. Check-in hanya melalui perangkat petugas/kios MPP terdaftar dan terautentikasi. Pemohon menunjukkan atau memindai barcode di perangkat itu. Pemegang barcode tidak otomatis berhak melakukan check-in melalui HP pribadi.
6. Pendaftaran langsung dibantu petugas yang berizin, memeriksa jadwal/kuota, dan langsung check-in. Tidak wajib menerbitkan barcode. Gunakan counter yang sama dengan pendaftaran web.
7. Scan ulang mengembalikan nomor yang sama tanpa memakai kuota lagi. Cetak ulang tidak menerbitkan nomor baru.
8. Semua loket pada IPP yang sama dapat melayani seluruh layanan IPP itu. Antrean memperoleh loket ketika dipanggil oleh operator yang ditugaskan.
9. Operator hanya dapat login pada shift/penugasan aktif. Login berhasil dicatat sebagai absensi; login ulang tidak menggandakan absensi penugasan yang sama. Hak melakukan aksi pelayanan juga diperiksa di server.
10. Hasil pelayanan dicatat per item_pengajuan. Satu tiket tindak lanjut (istilah bisnis: tiket aduan) untuk setiap item tertunda, dengan catatan wajib. Tiket ini bukan tiket keluhan umum. Saat sesi ditutup, status antrean awaiting bila ada item tertunda; completed bila semua selesai. Item selesai tetap completed, tidak ikut didaftarkan ulang.
11. Pendaftaran lanjutan hanya membawa item tertunda. Buat kunjungan, reservasi kuota, dan barcode baru; nomor baru terbit ketika check-in. Pertahankan hubungan ke item/tiket asal dan histori kunjungan lama.
12. Akun pemohon opsional. Super Admin, Admin IPP, dan Operator adalah tiga role pegawai utama. Petugas keamanan memakai permission terbatas pada akun pegawai; jangan otomatis memberi akses operasional loket. Admin IPP dibatasi ke IPP sendiri. Satu Admin IPP aktif per IPP.
13. Hanya layanan aktif dan disetujui Super Admin yang dapat dibooking. Penolakan memerlukan alasan dan dapat diajukan ulang.
14. Integrasi Dukcapil, WhatsApp/email, verifikasi kontak, printer, dan suara AI belum tersedia. Jangan mengarang endpoint, credential, keberhasilan pengiriman, atau verifikasi identitas. Sediakan interface dan adapter development yang jelas statusnya.

## Klarifikasi wajib sebelum bagian yang bergantung padanya diimplementasikan

Ajukan pertanyaan singkat untuk aturan berikut. Jelaskan contoh dan rekomendasi, lalu tunggu jawaban untuk bagian yang terdampak; lanjutkan fondasi yang independen.

- Aturan penggabungan sudah final. Tentukan mekanisme identitas pemohon stabil dan pembuktian kepemilikan guest lintas sesi; jangan cocokkan nama/email mentah atau menganggap barcode check-in sebagai hak mengubah pendaftaran.
- Granularitas rating per item selesai, skala 1–5 dan pembatasan satu kali masih perlu keputusan. Status campuran awaiting sudah final.
- Persetujuan booking all-or-nothing; pengembalian kuota saat batal; batas booking/check-in; perlakuan jadwal berubah setelah booking; multi-jenis dengan jam berbeda; satu IPP tutup ketika IPP lain masih buka.
- Batas panggil ulang, tidak hadir, antrean tersisa saat tutup, pelayanan melewati shift, dan pemohon yang dipanggil dua IPP bersamaan.
- Validasi pemilik tiket guest, kewajiban verifikasi kontak, masa berlaku tiket, dan pembatasan satu registrasi lanjutan aktif per tiket. Jangan membuka identitas hanya dengan nomor tiket yang mudah ditebak.

Catat keputusan dalam docs/decision-log.md. Jangan menyebut default rekomendasi sebagai keputusan pengguna. Kebijakan belum diputuskan harus dilabeli dan tidak diaktifkan diam-diam di production. Tidak perlu meminta persetujuan untuk detail teknis rutin yang tidak mengubah aturan bisnis.

## Arsitektur dan model domain

Gunakan modular monolith dengan domain/application/infrastructure/transport di dalam setiap modul, bukan hanya folder global berdasarkan layer. Modul awal: identity, catalog, workforce, registration, queue, feedback. Integrasi melalui port milik application. Pisahkan concern teknis seperti config, DB connection, logging, middleware, worker, dan observability di platform.

Domain tidak mengimpor Gin, sqlx, driver database, DTO HTTP, atau model persistence. Application mengorkestrasi use case, otorisasi, dan batas transaksi; transport memvalidasi format request dan memetakan error; infrastructure mengimplementasikan repository dengan sqlx. Gunakan context.Context, dependency injection eksplisit, interface kecil sesuai kebutuhan, dan Clock yang dapat diinjeksi. Jangan membuat generic repository, event sourcing, broker pesan, microservices, atau abstraksi rumit tanpa kebutuhan.

Identifikasi aggregate dan invariant sebelum coding. Registration menaungi identitas snapshot dan pilihan jenis/item; Queue mengatur nomor, status, klaim, dan penutupan sesi per IPP; DailyQuota adalah kapasitas jenis/tanggal. Katalog dan penugasan memiliki lifecycle sendiri. Koordinasi perubahan lintas aggregate yang harus atomik dilakukan application service dalam satu transaksi PostgreSQL, bukan melalui asynchronous event.

Gunakan ERD v2.1: pendaftaran, pendaftaran_jenis, item_pengajuan, antrean, kuota_harian, counter_antrean, sesi_pelayanan, tiket_tindak_lanjut, histori_antrean, serta master dan tabel teknis pendukung. Pertahankan snapshot identitas dan informasi layanan agar perubahan master tidak mengubah histori. Penugasan mingguan/bulanan menghasilkan penugasan bertanggal, bukan satu shift_id permanen pada pegawai.

## Persistensi dan integritas

Gunakan sqlx dengan driver PostgreSQL yang kompatibel database/sql. Pilih dan pin versi stabil yang kompatibel setelah memeriksa dokumentasi resmi. Gunakan BeginTxx, transaksi bertimeout, rollback saat gagal, dan commit sekali. Semua repository dalam satu use case transaksional harus memakai handle transaksi yang sama; jangan melakukan sebagian query melalui *sqlx.DB di luar transaksi.

Sediakan transaction runner atau UnitOfWork di application port dengan implementasi sqlx di infrastructure. Hindari tipe sqlx bocor ke domain. Parameterkan query. Whitelist kolom sorting. Gunakan SQL migration eksplisit, foreign key, CHECK, unique constraint, dan index sesuai query.

Wajib: unique token barcode; unique (pendaftaran_id, ipp_id); unique (ipp_id, tanggal_kunjungan, nomor_urut); unique kuota per jenis/tanggal; unique absensi per penugasan; unique tiket per item_asal; unique (pendaftaran_jenis_id, layanan_id); CHECK unit_kuota = 1. Nomor/loket nullable sebelum check-in/panggilan. Semua waktu kejadian memakai timestamptz; hari operasional dihitung di Asia/Jakarta. Tanggal kunjungan memakai date dan jam jadwal memakai time. Nilai hari diturunkan dari tanggal.

Jaga konsistensi lintas FK: layanan harus berada dalam jenis yang dipilih; kuota harus cocok jenis dan tanggal; item harus terhubung ke antrean dari pendaftaran dan IPP yang sama; operator/loket/shift harus milik IPP yang benar. Pilih composite FK/unique atau validasi transaksi dengan alasan yang terdokumentasi. CHECK saja tidak cukup untuk validasi lintas tabel. Master yang telah direferensikan dinonaktifkan, bukan cascade delete histori.

## Konkurensi dan ketahanan

Serialisasikan create-or-merge pada identitas pemohon stabil + IPP + tanggal, termasuk ketika baris pendaftaran belum ada (misalnya transaction advisory lock dengan key kanonis). Setelah menemukan pendaftaran pertama, lock pendaftaran dan antrean terkait, periksa called_at/status, duplikasi layanan, lalu tambahkan item. Lock yang sama pada antrean wajib dipakai jalur pemanggilan agar add-item dan call tidak lolos bersamaan. Lock kapasitas hanya untuk jenis baru; jangan membuat barcode, grup antrean, atau nomor baru bagi IPP yang sudah ada. Pertahankan hubungan pendaftaran_jenis dan identitas pendaftaran pertama. Jangan menggabungkan identitas berbeda. Identitas guest yang belum bisa dibuktikan harus melalui alur verifikasi, bukan penggabungan berdasarkan tebakan.

- Reservasi kuota tidak boleh melampaui kapasitas. Lock baris kuota dalam urutan deterministik, validasi seluruh pilihan di transaksi, lalu simpan reservasi dan booking secara atomik sesuai kebijakan yang dikonfirmasi. Perubahan kapasitas admin tidak boleh merusak reservasi aktif.
- Check-in mengunci pendaftaran, lalu counter IPP/tanggal dalam urutan yang konsisten. Gunakan increment atomik; jangan MAX(nomor)+1 atau mutex memory sebagai jaminan lintas instance. Retry scan tidak boleh menghasilkan nomor tambahan.
- Panggil berikutnya mengunci penugasan/loket dan ruang antrean IPP/tanggal dengan urutan lock terdokumentasi. Ambil nomor check_in terkecil dan klaim atomik. Satu loket/operator tidak boleh mengklaim dua antrean aktif bersamaan sebagai rancangan awal yang perlu dikonfirmasi. SKIP LOCKED tidak otomatis menjamin FIFO ketat; jangan menggunakannya tanpa menjelaskan konsekuensi urutan.
- Bedakan request_id untuk tracing dan Idempotency-Key untuk deduplikasi. Simpan scope, hash request, serta hasil transaksi; key sama dengan payload berbeda menghasilkan conflict. Scope guest harus terikat ke konteks/token yang tidak membuka data pemohon lain. Hindari key global yang dapat ditebak.
- Hasil item, tiket, perubahan antrean, dan histori yang terkait ditulis atomik. Reregistrasi harus mengunci tiket dan mencegah booking lanjutan ganda sesuai keputusan pengguna.
- Tulis outbox_event dalam transaksi yang sama dengan perubahan bisnis. Pengiriman dilakukan setelah commit oleh worker; retry dengan backoff dan deduplikasi event_id. Semantik pengiriman at-least-once, bukan klaim exactly-once.
- Kegagalan email, suara, display, atau printer tidak rollback booking/nomor yang sudah commit. Sediakan status pengiriman dan retry yang jujur.

## Keamanan dan kontrak API

RBAC ditambah permission dan scope IPP diperiksa di server pada setiap resource. Petugas check-in memerlukan permission yang sesuai dan kredensial perangkat MPP; kios memakai identitas perangkat dengan akses terbatas. CORS, menyembunyikan tombol, atau barcode saja bukan kontrol akses lokasi. Jelaskan mekanisme enrollment, rotasi/revokasi credential, TLS, dan pembatasan jaringan MPP bila tersedia.

Hash password memakai algoritma yang sesuai praktik saat implementasi. Token barcode dan akses tindak lanjut harus acak kuat, disimpan sebagai hash untuk validasi, memiliki purpose berbeda, serta tidak masuk log. Jangan memuat NIK/PII dalam barcode. Untuk cetak ulang barcode, rancang penyimpanan payload terenkripsi atau mekanisme aman lain; hash tidak dapat dikembalikan menjadi token asli.

Autentikasi memiliki expiry/revocation yang jelas. Jangan memakai role atau ipp_id dari body sebagai sumber otoritas. Redact data pribadi di log, batasi response monitor publik ke nomor/loket, terapkan pagination, rate limit endpoint sensitif, body limit, timeout, dan audit mutasi penting. Adapter verifikasi development dilarang otomatis aktif di production.

REST API /api/v1 dengan OpenAPI. Pisahkan endpoint publik, pemohon, pegawai, dan perangkat. Gunakan HTTP status yang benar. Response konsisten: {"statusCode":200,"error":false,"message":"Berhasil","data":{},"requestId":"..."}; list memakai data array dan meta pagination; error memakai data:null dan kode stabil. Respons bukan selalu HTTP 200.

GET jenis_layanan menyediakan layanan[], jadwal[], dan ringkasan kapasitas; standar melekat pada layanan. Sisa kuota dihitung untuk tanggal yang diminta. Sertakan contoh request/response dan curl tanpa secret nyata. Dokumentasikan transaksi, transisi status, otorisasi, dan error untuk setiap command.

## Urutan pengerjaan

A. Audit sumber dan repository, ringkas keputusan, ajukan klarifikasi yang memblokir, buat peta domain/invariant, ERD fisik usulan, dan daftar ADR.
B. Siapkan Go module, konfigurasi, Gin router, logging, health/readiness, koneksi sqlx, migration, Docker Compose PostgreSQL, Makefile, dan env.example tanpa credential nyata.
C. Implementasikan identity/permission, IPP, katalog/persetujuan, jadwal/kalender jenis, gerai/loket, penugasan/absensi. Verifikasi dengan test yang relevan.
D. Setelah keputusan kapasitas/booking jelas, implementasikan booking, kuota, device check-in, walk-in, counter dan idempotency sebagai vertical slice lengkap.
E. Implementasikan klaim antrean, hasil item, tiket per item, pendaftaran lanjutan, feedback dan laporan dengan kebijakan yang sudah diputuskan.
F. Tambahkan outbox, adapter development, kontrak event monitor, OpenAPI, seed development, panduan menjalankan/menguji/deploy, dan daftar integrasi yang masih belum tersedia.

Kerjakan bertahap sampai cakupan yang sudah diotorisasi selesai. Jangan berhenti pada scaffold. Jika konteks terbatas, simpan progress dan keputusan di repository agar bisa dilanjutkan. Jangan mengubah aturan yang belum disepakati untuk mengejar penyelesaian.

## Pengujian dan definisi selesai

Gunakan unit test untuk invariant/state machine; integration test pada PostgreSQL nyata untuk constraint, rollback dan konkurensi; HTTP test untuk validasi/authorization. Mock repository saja tidak membuktikan keamanan kuota/locking. Jalankan gofmt, go vet, go test ./..., go test -race ./... jika didukung, serta uji integrasi yang terdokumentasi. Laporkan test yang benar-benar dijalankan dan keterbatasannya.

Buktikan minimal: beberapa jenis dalam satu IPP menghasilkan satu nomor; beberapa IPP satu barcode; dua layanan satu jenis memakai satu unit; tambah layanan jenis sama mempertahankan pendaftaran/barcode/nomor/kuota; jenis baru menambah satu kuota jenis itu; layanan duplikat ditolak; add-item setelah panggilan ditolak; create-or-merge paralel dan add-item bersamaan dengan call menjaga invariant; dua transaksi berebut kuota terakhir hanya satu berhasil; request ulang tidak menggandakan booking; scan paralel menghasilkan nomor sama; dua loket mendapat antrean berbeda; double-click satu loket tidak mengklaim dua nomor; akses lintas IPP dan perangkat tidak sah ditolak; login luar shift ditolak; absensi tidak ganda; satu tiket per item tertunda; reregistrasi tidak membawa item selesai; histori tidak tertimpa; tanggal/jadwal invalid ditolak; rollback lintas jenis konsisten; kegagalan notifikasi/cetak tidak membuat nomor baru; kebijakan batas hari/shift diuji setelah disepakati.

Definition of done: aplikasi dapat dijalankan dari clean checkout, migration dan seed development bekerja, semua endpoint yang dinyatakan selesai mempunyai implementasi dan kontrak, invariant diuji, keputusan terbuka terlihat, serta tidak ada mock produksi tersembunyi. Jangan mengklaim production-ready ketika kebijakan operasional/integrasi belum selesai.

Mulai sekarang dengan membaca sumber dan repository, merangkum pemahaman, menyampaikan klarifikasi prioritas, dan mengerjakan fondasi yang tidak bergantung pada jawaban tersebut.
