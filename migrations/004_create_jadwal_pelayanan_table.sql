CREATE TABLE IF NOT EXISTS jadwal_jenis_layanan (
    jenis_id text NOT NULL REFERENCES jenis_layanan(id),
    hari text NOT NULL CHECK(hari IN ('Senin','Selasa','Rabu','Kamis','Jumat','Sabtu','Minggu')),
    jam_buka time NOT NULL,
    jam_tutup time NOT NULL,
    PRIMARY KEY(jenis_id,hari),
    CHECK(jam_buka < jam_tutup)
);
