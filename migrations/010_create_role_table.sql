-- One role has many pegawai. Stable codes preserve existing authorization.
CREATE TABLE IF NOT EXISTS role (
 kode text PRIMARY KEY,
 nama text NOT NULL UNIQUE
);
INSERT INTO role(kode,nama) VALUES
 ('super_admin','Super Admin'),
 ('admin_ipp','Admin IPP'),
 ('operator','Operator')
ON CONFLICT (kode) DO NOTHING;

-- Re-runnable: migrations are applied without a version ledger.
ALTER TABLE pegawai DROP CONSTRAINT IF EXISTS pegawai_role_fkey;
ALTER TABLE pegawai ADD CONSTRAINT pegawai_role_fkey
 FOREIGN KEY (role) REFERENCES role(kode)
 ON UPDATE RESTRICT ON DELETE RESTRICT;
CREATE INDEX IF NOT EXISTS pegawai_role_idx ON pegawai(role);
