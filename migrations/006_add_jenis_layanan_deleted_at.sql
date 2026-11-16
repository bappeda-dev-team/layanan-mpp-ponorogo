-- Soft deletion retains services and historic references.
ALTER TABLE jenis_layanan ADD COLUMN IF NOT EXISTS deleted_at timestamptz;
CREATE INDEX IF NOT EXISTS jenis_layanan_kode_ipp_visible_idx ON jenis_layanan(kode_ipp,id) WHERE deleted_at IS NULL;
