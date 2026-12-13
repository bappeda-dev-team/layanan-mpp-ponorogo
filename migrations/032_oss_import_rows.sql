CREATE TABLE IF NOT EXISTS oss_import_rows (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    source_file text NOT NULL,
    sheet_name text NOT NULL,
    row_number integer NOT NULL CHECK (row_number >= 2),
    cell_values jsonb NOT NULL CHECK (jsonb_typeof(cell_values) = 'object'),
    imported_at timestamptz NOT NULL DEFAULT now()
);
