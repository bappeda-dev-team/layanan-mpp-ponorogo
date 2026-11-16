ALTER TABLE auth_login_limit ADD COLUMN IF NOT EXISTS blocked_until timestamptz;
