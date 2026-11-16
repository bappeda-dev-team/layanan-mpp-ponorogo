ALTER TABLE auth_login_limit ADD COLUMN IF NOT EXISTS failure_count integer NOT NULL DEFAULT 0;
ALTER TABLE auth_login_limit ADD COLUMN IF NOT EXISTS success_count integer NOT NULL DEFAULT 0;
