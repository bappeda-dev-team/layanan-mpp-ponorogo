CREATE TABLE IF NOT EXISTS instansi_perangkat_daerah (
    id text PRIMARY KEY,
    kode_ipp text NOT NULL UNIQUE,
    ipp text NOT NULL,
    logo_img text
);
