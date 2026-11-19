ALTER TABLE instansi_perangkat_daerah ADD COLUMN IF NOT EXISTS singkatan text;

UPDATE instansi_perangkat_daerah AS ipp
SET singkatan = seed.singkatan
FROM (VALUES
    ('2.12.01', 'Dukcapil'),
    ('2.10.01', 'ATR/BPN'),
    ('5.02.01', 'Samsat'),
    ('1.00.04', 'Imigrasi')
) AS seed(kode_ipp, singkatan)
WHERE ipp.kode_ipp = seed.kode_ipp AND ipp.singkatan IS NULL;
