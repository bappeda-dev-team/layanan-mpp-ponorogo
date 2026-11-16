package migrations

import (
	"context"
	"database/sql"
	"mpp-be-consent/internal/platform/pii"
	"strings"
)

// Convert one row at a time so Executor works for both sqlx.DB and sqlx.Tx.
// The CLI wraps the complete migration in a transaction.
func protectEmployees(ctx context.Context, db Executor) error {
	p, err := pii.Load()
	if err != nil {
		return err
	}
	for {
		var id, email string
		var nip sql.NullString
		err = db.QueryRowContext(ctx, `SELECT id,email,nip FROM pegawai WHERE email NOT LIKE 'h1:%' OR (nip IS NOT NULL AND nip NOT LIKE 'enc1:%') LIMIT 1 FOR UPDATE`).Scan(&id, &email, &nip)
		if err == sql.ErrNoRows {
			for name, expression := range map[string]string{
				"pegawai_email_protected": `email ~ '^h1:[0-9a-f]{64}$'`,
				"pegawai_nip_protected":   `(nip IS NULL AND nip_hash IS NULL) OR (nip IS NOT NULL AND nip_hash IS NOT NULL AND nip LIKE 'enc1:%' AND nip_hash ~ '^h1:[0-9a-f]{64}$')`,
			} {
				var exists bool
				if err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_constraint WHERE conrelid='pegawai'::regclass AND conname=$1)`, name).Scan(&exists); err != nil {
					return err
				}
				if !exists {
					if _, err := db.ExecContext(ctx, "ALTER TABLE pegawai ADD CONSTRAINT "+name+" CHECK ("+expression+")"); err != nil {
						return err
					}
				}
			}
			return nil
		}
		if err != nil {
			return err
		}
		if !strings.HasPrefix(email, "h1:") {
			email = p.Hash("email", email)
		}
		var nipHash any
		if nip.Valid {
			plain := nip.String
			if strings.HasPrefix(plain, "enc1:") {
				plain, err = p.Decrypt(id, plain)
				if err != nil {
					return err
				}
			}
			nipHash = p.Hash("nip", plain)
			nip.String, err = p.Encrypt(id, plain)
			if err != nil {
				return err
			}
		}
		if _, err = db.ExecContext(ctx, "UPDATE pegawai SET email=$2,nip=$3,nip_hash=$4 WHERE id=$1", id, email, nip, nipHash); err != nil {
			return err
		}
	}
}
