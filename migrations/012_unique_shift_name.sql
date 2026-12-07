-- Keep the old scope until migration 031 replaces it.
DO $$
BEGIN
    IF to_regclass('shift_ipp_hari_nama_unique') IS NULL THEN
        CREATE UNIQUE INDEX IF NOT EXISTS shift_ipp_nama_unique ON shift(kode_ipp,lower(btrim(nama)));
    END IF;
END $$;
