ALTER TABLE pendaftaran DROP CONSTRAINT IF EXISTS pendaftaran_status_check;

UPDATE pendaftaran
SET status = 'canceled'
WHERE status = 'cancelled';

UPDATE pendaftaran
SET snapshot = jsonb_set(snapshot - 'mode', '{status}', to_jsonb(status))
WHERE snapshot ? 'mode' OR snapshot->>'status' IS DISTINCT FROM status;

ALTER TABLE pendaftaran ADD CONSTRAINT pendaftaran_status_check
CHECK (status IN ('booked', 'check_in', 'called', 'serving', 'completed', 'canceled', 'awaiting'));
