CREATE TABLE IF NOT EXISTS oss_import_months (
    period date PRIMARY KEY CHECK (EXTRACT(DAY FROM period) = 1)
);

ALTER TABLE oss_import_rows
    ADD COLUMN IF NOT EXISTS period date REFERENCES oss_import_months(period) ON DELETE CASCADE,
    ADD COLUMN IF NOT EXISTS requested_on date;

CREATE INDEX IF NOT EXISTS oss_import_rows_period_id ON oss_import_rows(period, id);
