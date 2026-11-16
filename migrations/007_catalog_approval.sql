ALTER TABLE jenis_layanan ADD COLUMN IF NOT EXISTS revision bigint NOT NULL DEFAULT 1 CHECK(revision>0);
ALTER TABLE jenis_layanan ADD COLUMN IF NOT EXISTS status_verifikasi text NOT NULL DEFAULT 'pending' CHECK(status_verifikasi IN ('draft','pending','approved','rejected'));
ALTER TABLE layanan ADD COLUMN IF NOT EXISTS deleted_at timestamptz;
CREATE TABLE IF NOT EXISTS pengajuan_katalog (
 id text PRIMARY KEY,
 jenis_id text NOT NULL REFERENCES jenis_layanan(id),
 revision bigint NOT NULL,
 status text NOT NULL CHECK(status IN ('pending','approved','rejected','superseded')),
 snapshot jsonb NOT NULL,
 submitted_by text NOT NULL,
 submitted_at timestamptz NOT NULL,
 reviewed_by text,
 reviewed_at timestamptz,
 catatan text,
 CHECK(status<>'rejected' OR (catatan IS NOT NULL AND length(trim(catatan))>0)),
 UNIQUE(jenis_id,revision)
);
CREATE UNIQUE INDEX IF NOT EXISTS pengajuan_one_pending ON pengajuan_katalog(jenis_id) WHERE status='pending';
