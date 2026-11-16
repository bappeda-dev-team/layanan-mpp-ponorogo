CREATE TABLE IF NOT EXISTS hari_libur (
 id text PRIMARY KEY,
 tanggal date NOT NULL,
 kode_ipp text REFERENCES instansi_perangkat_daerah(kode_ipp),
 keterangan text NOT NULL CHECK(length(btrim(keterangan)) BETWEEN 1 AND 1000),
 created_by text REFERENCES pegawai(id),
 created_at timestamptz NOT NULL DEFAULT now(),
 deleted_at timestamptz
);
CREATE UNIQUE INDEX IF NOT EXISTS hari_libur_scope_date_unique ON hari_libur(tanggal,COALESCE(kode_ipp,'')) WHERE deleted_at IS NULL;
CREATE TABLE IF NOT EXISTS pendaftaran (
 id text PRIMARY KEY,
 token_hash text UNIQUE NOT NULL,
 snapshot jsonb NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE pendaftaran ADD COLUMN IF NOT EXISTS tanggal_kunjungan date;
ALTER TABLE pendaftaran ADD COLUMN IF NOT EXISTS status text NOT NULL DEFAULT 'booked' CHECK(status IN ('booked','cancelled'));
CREATE TABLE IF NOT EXISTS pendaftaran_jenis (
 pendaftaran_id text NOT NULL REFERENCES pendaftaran(id) ON DELETE CASCADE,
 jenis_id text NOT NULL REFERENCES jenis_layanan(id),
 tanggal date NOT NULL,
 PRIMARY KEY(pendaftaran_id,jenis_id)
);
CREATE INDEX IF NOT EXISTS pendaftaran_jenis_date_idx ON pendaftaran_jenis(jenis_id,tanggal);
-- Preserve existing snapshots and recover quota use for dated legacy registrations.
UPDATE pendaftaran SET tanggal_kunjungan=COALESCE(snapshot->>'tanggal_kunjungan',snapshot->>'tanggalKunjungan')::date
WHERE tanggal_kunjungan IS NULL AND COALESCE(snapshot->>'tanggal_kunjungan',snapshot->>'tanggalKunjungan','') ~ '^\d{4}-\d{2}-\d{2}$';
UPDATE pendaftaran SET status='cancelled' WHERE snapshot->>'status' IN ('cancelled','dibatalkan');
INSERT INTO pendaftaran_jenis(pendaftaran_id,jenis_id,tanggal)
SELECT DISTINCT p.id,j.id,p.tanggal_kunjungan FROM pendaftaran p
CROSS JOIN LATERAL jsonb_array_elements(CASE WHEN jsonb_typeof(p.snapshot->'layanan')='array' THEN p.snapshot->'layanan' ELSE '[]'::jsonb END) s
JOIN jenis_layanan j ON j.id=COALESCE(s->>'jenis_id',s->>'jenisId')
WHERE p.tanggal_kunjungan IS NOT NULL ON CONFLICT DO NOTHING;
