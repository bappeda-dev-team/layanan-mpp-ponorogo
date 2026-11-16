-- BEGIN/COMMIT are managed by the Go seed runner.
INSERT INTO instansi_perangkat_daerah (id, kode_ipp, ipp) VALUES
 ('381604','2.12.01','Dukcapil'),
 ('726153','2.10.01','ATR/BPN'),
 ('594208','5.02.01','Samsat'),
 ('847320','1.00.04','Imigrasi')
ON CONFLICT (kode_ipp) DO NOTHING;


