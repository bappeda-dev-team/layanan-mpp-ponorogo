CREATE TABLE IF NOT EXISTS oss_national_holidays (
    tanggal date PRIMARY KEY
);

-- SKB 1497/2025, 2/2025, 5/2025, Lampiran A (libur nasional 2026).
-- https://jdih.kemnaker.go.id/peraturan/detail/2723/keputusan-menteri-ketenagakerjaan-nomor-2-tahun-2025
INSERT INTO oss_national_holidays (tanggal) VALUES
    ('2026-01-01'), ('2026-01-16'), ('2026-02-17'), ('2026-03-19'),
    ('2026-03-21'), ('2026-03-22'), ('2026-04-03'), ('2026-04-05'),
    ('2026-05-01'), ('2026-05-14'), ('2026-05-27'), ('2026-05-31'),
    ('2026-06-01'), ('2026-06-16'), ('2026-08-17'), ('2026-08-25'),
    ('2026-12-25')
ON CONFLICT (tanggal) DO NOTHING;

-- SKB 1205/2026, 3/2026, 2/2026, Lampiran A (libur nasional 2027).
-- https://data-jdih.menpan.go.id/dokumen/2026skb002.pdf#page=4
INSERT INTO oss_national_holidays (tanggal) VALUES
    ('2027-01-01'), ('2027-01-05'), ('2027-02-06'), ('2027-03-08'),
    ('2027-03-10'), ('2027-03-11'), ('2027-03-26'), ('2027-03-28'),
    ('2027-05-01'), ('2027-05-06'), ('2027-05-17'), ('2027-05-20'),
    ('2027-06-01'), ('2027-06-06'), ('2027-08-15'), ('2027-08-17'),
    ('2027-12-25'), ('2027-12-26')
ON CONFLICT (tanggal) DO NOTHING;
