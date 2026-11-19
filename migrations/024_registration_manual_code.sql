ALTER TABLE pendaftaran ADD COLUMN IF NOT EXISTS manual_code text
CHECK (manual_code ~ '^[A-HJ-NP-Z2-9]{8}$' AND manual_code ~ '[A-Z]' AND manual_code ~ '[2-9]');

CREATE UNIQUE INDEX IF NOT EXISTS pendaftaran_manual_code_unique ON pendaftaran(manual_code);
