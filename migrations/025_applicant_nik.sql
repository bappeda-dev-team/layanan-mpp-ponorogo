ALTER TABLE "user"
    ADD COLUMN IF NOT EXISTS nik text CHECK (nik LIKE $pattern$enc1:%$pattern$);

-- Migration 022 supplies nip. Ensure it exists for standalone retries.
ALTER TABLE "user" ADD COLUMN IF NOT EXISTS nip text;
UPDATE "user" SET nik = nip WHERE nik IS NULL AND nip IS NOT NULL;
ALTER TABLE "user" DROP COLUMN nip;

UPDATE pendaftaran
SET snapshot = jsonb_set(
    snapshot, '{pemohon}',
    ((snapshot->'pemohon') - 'nip') ||
    jsonb_build_object('nik', COALESCE(snapshot#>'{pemohon,nik}', snapshot#>'{pemohon,nip}'))
)
WHERE jsonb_typeof(snapshot->'pemohon') = 'object' AND (snapshot->'pemohon') ? 'nip';
