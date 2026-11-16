-- Requires registration storage provisioned by migration 016.
ALTER TABLE pendaftaran ADD COLUMN IF NOT EXISTS user_id text REFERENCES "user"(user_id);
CREATE INDEX IF NOT EXISTS pendaftaran_user_created_idx ON pendaftaran(user_id,created_at DESC);
