-- Prevent duplicate live type names within the same IPP, including concurrent writes.
CREATE UNIQUE INDEX IF NOT EXISTS jenis_layanan_ipp_nama_unique
ON jenis_layanan(kode_ipp,lower(btrim(jenis_layanan))) WHERE deleted_at IS NULL;
