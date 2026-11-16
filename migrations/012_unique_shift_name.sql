-- Names are case-insensitive and ignore surrounding whitespace, scoped to IPP.
CREATE UNIQUE INDEX IF NOT EXISTS shift_ipp_nama_unique ON shift(kode_ipp,lower(btrim(nama)));
