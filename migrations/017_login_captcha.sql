CREATE TABLE IF NOT EXISTS auth_captcha (
 id text PRIMARY KEY,
 client_hash text NOT NULL,
 answer_hash text NOT NULL,
 expires_at timestamptz NOT NULL,
 used_at timestamptz,
 created_at timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS auth_captcha_client_created_idx ON auth_captcha(client_hash,created_at);
CREATE INDEX IF NOT EXISTS auth_captcha_expiry_idx ON auth_captcha(expires_at);
