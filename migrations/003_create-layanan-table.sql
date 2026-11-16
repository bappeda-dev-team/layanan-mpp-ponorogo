CREATE TABLE IF NOT EXISTS layanan (
    id text PRIMARY KEY,
    jenis_id text NOT NULL REFERENCES jenis_layanan(id),
    layanan text NOT NULL,
    deskripsi text NOT NULL,
    estimasi_durasi integer CHECK(estimasi_durasi >= 0),
    persyaratan jsonb NOT NULL DEFAULT '{}'::jsonb CHECK(jsonb_typeof(persyaratan) = 'object'),
    standar_pelayanan jsonb NOT NULL DEFAULT '{}'::jsonb CHECK(jsonb_typeof(standar_pelayanan) = 'object'),
    is_aktif boolean NOT NULL DEFAULT true
);
