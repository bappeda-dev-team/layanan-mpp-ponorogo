package repository

import (
	"context"
	"fmt"
	"github.com/jmoiron/sqlx"
	"mpp-be-consent/internal/platform/pii"
	"mpp-be-consent/internal/platform/security/password"
	"mpp-be-consent/internal/platform/security/token"
	"net/mail"
	"strings"
)

// SeedSuperAdmin creates only the configured Super Admin, without promoting or resetting existing accounts.
func SeedSuperAdmin(ctx context.Context, tx *sqlx.Tx, email, plain string, hasher password.Hasher) error {
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 || len(plain) < 1 || len(plain) > 72 {
		return fmt.Errorf("set SEED_SUPERADMIN_EMAIL and SEED_SUPERADMIN_PASSWORD (1–72 bytes)")
	}
	protector, err := pii.Load()
	if err != nil {
		return err
	}
	emailHash := protector.Hash("email", email)
	var role string
	rows, err := tx.QueryxContext(ctx, "SELECT role FROM pegawai WHERE email=$1", emailHash)
	if err != nil {
		return err
	}
	exists := rows.Next()
	if exists {
		err = rows.Scan(&role)
	}
	rowErr := rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if rowErr != nil {
		return rowErr
	}
	if exists {
		if role != "super_admin" {
			return fmt.Errorf("configured seed email belongs to another role; no promotion performed")
		}
		return nil
	}
	key, err := token.Generate()
	if err != nil {
		return err
	}
	hash, err := hasher.Hash(plain)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO pegawai(id,role,nama,email,password_hash) VALUES($1,'super_admin','Super Admin',$2,$3)", key, emailHash, hash)
	return err
}
