-- Conditional steps are selected by legacy.go and executed in the migration transaction.
-- This avoids requiring PL/pgSQL for compatibility with local PostgreSQL installations.
-- step: copy-ipp
INSERT INTO instansi_perangkat_daerah(id,kode_ipp,ipp) SELECT id,id,nama FROM ipp ON CONFLICT DO NOTHING;
-- step: rename-jenis
ALTER TABLE jenis_layanan RENAME COLUMN ipp_id TO kode_ipp;
ALTER TABLE jenis_layanan RENAME COLUMN nama TO jenis_layanan;
ALTER TABLE jenis_layanan RENAME COLUMN kapasitas TO kuota;
ALTER TABLE jenis_layanan ADD COLUMN IF NOT EXISTS kode_gerai text NOT NULL DEFAULT 'GERAI-DUMMY';
ALTER TABLE jenis_layanan ADD COLUMN IF NOT EXISTS status text NOT NULL DEFAULT 'aktif';
ALTER TABLE jenis_layanan ADD COLUMN IF NOT EXISTS catatan text;
ALTER TABLE jenis_layanan DROP CONSTRAINT IF EXISTS jenis_layanan_ipp_id_fkey;
ALTER TABLE jenis_layanan ADD CONSTRAINT jenis_layanan_kode_ipp_fkey FOREIGN KEY(kode_ipp) REFERENCES instansi_perangkat_daerah(kode_ipp);
-- step: rename-layanan
ALTER TABLE layanan RENAME COLUMN nama TO layanan;
ALTER TABLE layanan RENAME COLUMN aktif TO is_aktif;
-- step: rename-estimasi
ALTER TABLE layanan RENAME COLUMN estimasi_durat TO estimasi_durasi;
-- step: add-fields
ALTER TABLE layanan ADD COLUMN IF NOT EXISTS deskripsi text NOT NULL DEFAULT '';
ALTER TABLE layanan ADD COLUMN IF NOT EXISTS estimasi_durasi integer CHECK(estimasi_durasi >= 0);
ALTER TABLE layanan ADD COLUMN IF NOT EXISTS standar_pelayanan jsonb NOT NULL DEFAULT '{}'::jsonb CHECK(jsonb_typeof(standar_pelayanan)='object');
-- step: convert-persyaratan
ALTER TABLE layanan ALTER COLUMN persyaratan TYPE jsonb USING jsonb_build_object('uraian',persyaratan);
ALTER TABLE layanan ADD CONSTRAINT layanan_persyaratan_object CHECK(jsonb_typeof(persyaratan)='object');
-- step: ensure-defaults
ALTER TABLE layanan ALTER COLUMN persyaratan SET DEFAULT '{}'::jsonb;
-- step: copy-standard
UPDATE layanan l SET standar_pelayanan=s.komponen FROM standar_pelayanan s WHERE s.layanan_id=l.id AND l.standar_pelayanan='{}'::jsonb;
-- step: convert-hari
ALTER TABLE jadwal_jenis_layanan DROP CONSTRAINT IF EXISTS jadwal_jenis_layanan_hari_check;
ALTER TABLE jadwal_jenis_layanan ALTER COLUMN hari TYPE text USING CASE hari WHEN 1 THEN 'Senin' WHEN 2 THEN 'Selasa' WHEN 3 THEN 'Rabu' WHEN 4 THEN 'Kamis' WHEN 5 THEN 'Jumat' WHEN 6 THEN 'Sabtu' WHEN 7 THEN 'Minggu' END;
ALTER TABLE jadwal_jenis_layanan ADD CONSTRAINT jadwal_jenis_layanan_hari_check CHECK(hari IN ('Senin','Selasa','Rabu','Kamis','Jumat','Sabtu','Minggu'));
