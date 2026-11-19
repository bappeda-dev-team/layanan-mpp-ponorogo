-- BEGIN/COMMIT are managed by the Go seed runner.
INSERT INTO instansi_perangkat_daerah (id, kode_ipp, ipp, singkatan) VALUES
 ('381604','2.12.01','Dukcapil','Dukcapil'),
 ('726153','2.10.01','ATR/BPN','ATR/BPN'),
 ('594208','5.02.01','Samsat','Samsat'),
 ('847320','1.00.04','Imigrasi','Imigrasi')
ON CONFLICT (kode_ipp) DO NOTHING;


