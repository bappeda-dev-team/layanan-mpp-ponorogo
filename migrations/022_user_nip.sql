ALTER TABLE "user"
    ADD COLUMN IF NOT EXISTS nip text CHECK (nip LIKE 'enc1:%');
