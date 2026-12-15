ALTER TABLE layanan
    DROP CONSTRAINT IF EXISTS layanan_estimasi_durasi_check,
    DROP CONSTRAINT IF EXISTS layanan_estimasi_durat_check,
    ALTER COLUMN estimasi_durasi TYPE text USING estimasi_durasi::text;
