-- Data conversion is performed by the Go migration runner with PII_MASTER_KEY.
ALTER TABLE pegawai ADD COLUMN IF NOT EXISTS nip_hash text;
CREATE UNIQUE INDEX IF NOT EXISTS pegawai_nip_hash_unique ON pegawai(nip_hash);
