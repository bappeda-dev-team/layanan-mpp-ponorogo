CREATE UNIQUE INDEX IF NOT EXISTS shift_ipp_hari_nama_unique
    ON shift(kode_ipp, COALESCE(shift_hari_id, ''), lower(btrim(nama)));

DROP INDEX IF EXISTS shift_ipp_nama_unique;
