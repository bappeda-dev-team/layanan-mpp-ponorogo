-- The Go runner archives gerai first; retain all old rows for recovery.
ALTER TABLE instansi_perangkat_daerah ADD COLUMN IF NOT EXISTS kode_gerai text;
-- Fail on multiple codes instead of silently choosing one.
UPDATE instansi_perangkat_daerah i SET kode_gerai=(
 SELECT DISTINCT x.kode_gerai FROM (
  SELECT kode_ipp,kode_gerai FROM gerai_legacy
  UNION SELECT kode_ipp,kode_gerai FROM jenis_layanan
  UNION SELECT kode_ipp,kode_gerai FROM loket
  UNION SELECT kode_ipp,kode_gerai FROM instansi_perangkat_daerah
 ) x WHERE x.kode_ipp=i.kode_ipp AND x.kode_gerai IS NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS ipp_kode_gerai_unique ON instansi_perangkat_daerah(kode_gerai);
CREATE UNIQUE INDEX IF NOT EXISTS ipp_gerai_pair_unique ON instansi_perangkat_daerah(kode_ipp,kode_gerai);
ALTER TABLE loket DROP CONSTRAINT IF EXISTS loket_kode_ipp_kode_gerai_fkey;
ALTER TABLE loket ADD CONSTRAINT loket_kode_ipp_kode_gerai_fkey
 FOREIGN KEY(kode_ipp,kode_gerai) REFERENCES instansi_perangkat_daerah(kode_ipp,kode_gerai);
