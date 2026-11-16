CREATE TABLE IF NOT EXISTS "user" (
 user_id text PRIMARY KEY,
 nama text NOT NULL,
 alamat text NOT NULL,
 email text NOT NULL UNIQUE CHECK(email ~ '^h1:[0-9a-f]{64}$'),
 jenis_kelamin text NOT NULL CHECK(jenis_kelamin IN ('L','P')),
 tempat_lahir text NOT NULL,
 tanggal_lahir date NOT NULL,
 nomor_telepon text NOT NULL CHECK(nomor_telepon LIKE 'enc1:%'),
 password text NOT NULL,
 aktif boolean NOT NULL DEFAULT true,
 created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS user_sessions (
 id text PRIMARY KEY,
 user_id text NOT NULL REFERENCES "user"(user_id),
 token_hash text NOT NULL UNIQUE,
 created_at timestamptz NOT NULL,
 expires_at timestamptz NOT NULL,
 revoked_at timestamptz
);
