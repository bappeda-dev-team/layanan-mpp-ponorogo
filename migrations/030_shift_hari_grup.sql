CREATE TABLE IF NOT EXISTS shift_hari (
    id text PRIMARY KEY,
    kode_ipp text NOT NULL REFERENCES instansi_perangkat_daerah(kode_ipp),
    hari integer[] NOT NULL CHECK (cardinality(hari) BETWEEN 1 AND 7 AND hari <@ ARRAY[1,2,3,4,5,6,7]),
    UNIQUE (id, kode_ipp),
    UNIQUE (kode_ipp, hari)
);

ALTER TABLE shift ADD COLUMN IF NOT EXISTS shift_hari_id text;
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT FROM pg_constraint WHERE conrelid = 'shift'::regclass AND conname = 'shift_hari_ipp_fkey'
    ) THEN
        ALTER TABLE shift ADD CONSTRAINT shift_hari_ipp_fkey
            FOREIGN KEY (shift_hari_id, kode_ipp) REFERENCES shift_hari(id, kode_ipp);
    END IF;
END $$;
