CREATE TABLE IF NOT EXISTS jenis_layanan (
    id text PRIMARY KEY,
    kode_ipp text NOT NULL REFERENCES instansi_perangkat_daerah(kode_ipp),
    kode_gerai text NOT NULL,
    jenis_layanan text NOT NULL,
    kuota integer NOT NULL CHECK(kuota >= 0),
    status text NOT NULL,
    catatan text
);
