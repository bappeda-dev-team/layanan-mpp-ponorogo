-- Weekly rules are separate from dated occurrences so attendance history is preserved.
CREATE TABLE IF NOT EXISTS penugasan_mingguan (
 id text PRIMARY KEY,
 kode_ipp text NOT NULL,
 pegawai_id text NOT NULL,
 loket_id text NOT NULL,
 shift_id text NOT NULL,
 hari integer[] NOT NULL CHECK(cardinality(hari)>0 AND hari <@ ARRAY[1,2,3,4,5,6,7]),
 aktif boolean NOT NULL DEFAULT true,
 FOREIGN KEY(pegawai_id,kode_ipp) REFERENCES pegawai(id,kode_ipp),
 FOREIGN KEY(loket_id,kode_ipp) REFERENCES loket(id,kode_ipp),
 FOREIGN KEY(shift_id,kode_ipp) REFERENCES shift(id,kode_ipp)
);
ALTER TABLE penugasan_operator ADD COLUMN IF NOT EXISTS mingguan_id text REFERENCES penugasan_mingguan(id);
-- Only unconverted records are backfilled; rerunning migrations never changes rules.
INSERT INTO penugasan_mingguan(id,kode_ipp,pegawai_id,loket_id,shift_id,hari,aktif)
 SELECT min(id),kode_ipp,pegawai_id,loket_id,shift_id,array_agg(DISTINCT extract(isodow FROM tanggal)::int),aktif
 FROM penugasan_operator WHERE mingguan_id IS NULL
 GROUP BY kode_ipp,pegawai_id,loket_id,shift_id,aktif ON CONFLICT(id) DO NOTHING;
UPDATE penugasan_operator n SET mingguan_id=w.id FROM penugasan_mingguan w
 WHERE n.mingguan_id IS NULL AND (n.kode_ipp,n.pegawai_id,n.loket_id,n.shift_id,n.aktif)=(w.kode_ipp,w.pegawai_id,w.loket_id,w.shift_id,w.aktif);
CREATE UNIQUE INDEX IF NOT EXISTS penugasan_occurrence ON penugasan_operator(mingguan_id,tanggal);
