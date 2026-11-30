package role

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
	id "mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/pkg/apperror"
)

type Role struct {
	Kode string `json:"kode" db:"kode"`
	Nama string `json:"nama" db:"nama"`
}

type Repository struct{ DB *sqlx.DB }

func (r Repository) List(ctx context.Context) ([]Role, error) {
	out := []Role{}
	err := r.DB.SelectContext(ctx, &out, "SELECT kode, nama FROM role ORDER BY kode")
	return out, err
}

func (r Repository) Create(ctx context.Context, v Role) (Role, error) {
	var out Role
	err := r.DB.GetContext(ctx, &out, "INSERT INTO role(kode, nama) VALUES ($1, $2) RETURNING kode, nama", v.Kode, v.Nama)
	return out, roleError(err)
}

func (r Repository) Update(ctx context.Context, kode, nama string) (Role, error) {
	var out Role
	err := r.DB.GetContext(ctx, &out, "UPDATE role SET nama = $2 WHERE kode = $1 RETURNING kode, nama", kode, nama)
	return out, roleError(err)
}

func (r Repository) Delete(ctx context.Context, kode string) error {
	switch id.Role(kode) {
	case id.SuperAdmin, id.AdminIPP, id.Operator:
		return apperror.Conflict("Role bawaan tidak dapat dihapus")
	}
	var deleted string
	err := r.DB.GetContext(ctx, &deleted, "DELETE FROM role WHERE kode = $1 RETURNING kode", kode)
	return roleError(err)
}

func roleError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return apperror.NotFound("Role tidak ditemukan")
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505":
			return apperror.Conflict("Kode atau nama role sudah digunakan")
		case "23503":
			return apperror.Conflict("Role masih digunakan")
		}
	}
	return err
}
