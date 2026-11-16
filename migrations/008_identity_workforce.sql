CREATE TABLE IF NOT EXISTS pegawai (
 id text PRIMARY KEY,
 kode_ipp text REFERENCES instansi_perangkat_daerah(kode_ipp),
 role text NOT NULL CHECK(role IN ('super_admin','admin_ipp','operator')),
 nama text NOT NULL,
 email text NOT NULL UNIQUE CHECK(email=lower(trim(email))),
 nip text UNIQUE,
 password_hash text NOT NULL,
 aktif boolean NOT NULL DEFAULT true,
 created_by text REFERENCES pegawai(id),
 created_at timestamptz NOT NULL DEFAULT now(),
 CHECK((role='super_admin' AND kode_ipp IS NULL) OR (role<>'super_admin' AND kode_ipp IS NOT NULL)),
 UNIQUE(id,kode_ipp)
);
CREATE UNIQUE INDEX IF NOT EXISTS one_admin_per_ipp ON pegawai(kode_ipp) WHERE role='admin_ipp' AND aktif;
CREATE TABLE IF NOT EXISTS gerai (
 kode_ipp text NOT NULL REFERENCES instansi_perangkat_daerah(kode_ipp),
 kode_gerai text NOT NULL,
 nama text NOT NULL,
 PRIMARY KEY(kode_ipp,kode_gerai)
);
CREATE TABLE IF NOT EXISTS loket (
 id text PRIMARY KEY,
 kode_ipp text NOT NULL,
 kode_gerai text NOT NULL,
 nomor_loket text NOT NULL,
 aktif boolean NOT NULL DEFAULT true,
 FOREIGN KEY(kode_ipp,kode_gerai) REFERENCES gerai(kode_ipp,kode_gerai),
 UNIQUE(kode_ipp,nomor_loket), UNIQUE(id,kode_ipp)
);
CREATE TABLE IF NOT EXISTS shift (
 id text PRIMARY KEY,
 kode_ipp text NOT NULL REFERENCES instansi_perangkat_daerah(kode_ipp),
 nama text NOT NULL,
 jam_mulai time NOT NULL,
 jam_selesai time NOT NULL,
 aktif boolean NOT NULL DEFAULT true,
 CHECK(jam_mulai<>jam_selesai),
 UNIQUE(id,kode_ipp)
);
CREATE TABLE IF NOT EXISTS penugasan_operator (
 id text PRIMARY KEY,
 kode_ipp text NOT NULL,
 pegawai_id text NOT NULL,
 loket_id text NOT NULL,
 shift_id text NOT NULL,
 tanggal date NOT NULL,
 mulai_at timestamptz NOT NULL,
 selesai_at timestamptz NOT NULL,
 aktif boolean NOT NULL DEFAULT true,
 FOREIGN KEY(pegawai_id,kode_ipp) REFERENCES pegawai(id,kode_ipp),
 FOREIGN KEY(loket_id,kode_ipp) REFERENCES loket(id,kode_ipp),
 FOREIGN KEY(shift_id,kode_ipp) REFERENCES shift(id,kode_ipp),
 CHECK(selesai_at>mulai_at)
);
CREATE INDEX IF NOT EXISTS penugasan_pegawai_time ON penugasan_operator(pegawai_id,mulai_at,selesai_at) WHERE aktif;
CREATE INDEX IF NOT EXISTS penugasan_loket_time ON penugasan_operator(loket_id,mulai_at,selesai_at) WHERE aktif;
CREATE TABLE IF NOT EXISTS absensi (
 id text PRIMARY KEY,
 penugasan_id text NOT NULL UNIQUE REFERENCES penugasan_operator(id),
 jam_masuk timestamptz NOT NULL,
 jam_pulang timestamptz,
 CHECK(jam_pulang IS NULL OR jam_pulang>=jam_masuk)
);
CREATE TABLE IF NOT EXISTS auth_sessions (
 id text PRIMARY KEY,
 token_hash text NOT NULL UNIQUE,
 pegawai_id text NOT NULL REFERENCES pegawai(id),
 penugasan_id text REFERENCES penugasan_operator(id),
 created_at timestamptz NOT NULL,
 expires_at timestamptz NOT NULL,
 revoked_at timestamptz,
 logout_at timestamptz,
 ended_reason text,
 CHECK(expires_at>created_at)
);
CREATE INDEX IF NOT EXISTS sessions_actor ON auth_sessions(pegawai_id) WHERE revoked_at IS NULL;
CREATE TABLE IF NOT EXISTS auth_login_limit (
 key_hash text PRIMARY KEY,
 window_at timestamptz NOT NULL,
 attempts integer NOT NULL CHECK(attempts>0)
);
