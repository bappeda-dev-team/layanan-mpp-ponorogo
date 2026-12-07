CREATE TABLE IF NOT EXISTS urutan_antrean_harian (
    kode_ipp text NOT NULL REFERENCES instansi_perangkat_daerah(kode_ipp),
    tanggal date NOT NULL,
    nomor_terakhir bigint NOT NULL CHECK (nomor_terakhir > 0),
    PRIMARY KEY (kode_ipp, tanggal)
);

CREATE TABLE IF NOT EXISTS antrean (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pendaftaran_id text NOT NULL REFERENCES pendaftaran(id),
    kode_ipp text NOT NULL REFERENCES instansi_perangkat_daerah(kode_ipp),
    kode_gerai text NOT NULL,
    tanggal date NOT NULL,
    urutan bigint NOT NULL CHECK (urutan > 0),
    nomor_antrean text NOT NULL,
    status text NOT NULL CHECK (status IN ('check_in', 'called', 'serving', 'completed', 'canceled', 'awaiting')),
    loket_id text,
    FOREIGN KEY (loket_id, kode_ipp) REFERENCES loket(id, kode_ipp),
    UNIQUE (pendaftaran_id, kode_ipp),
    UNIQUE (kode_ipp, tanggal, urutan)
);

CREATE UNIQUE INDEX IF NOT EXISTS antrean_loket_aktif_unique
    ON antrean (loket_id, tanggal) WHERE status IN ('called', 'serving');

CREATE TABLE IF NOT EXISTS riwayat_antrean (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    antrean_id bigint NOT NULL REFERENCES antrean(id),
    status text NOT NULL CHECK (status IN ('check_in', 'called', 'serving', 'completed', 'canceled', 'awaiting')),
    waktu timestamptz NOT NULL,
    loket_id text REFERENCES loket(id),
    pegawai_id text REFERENCES pegawai(id)
);
CREATE INDEX IF NOT EXISTS riwayat_antrean_antrean_idx ON riwayat_antrean (antrean_id, id);
