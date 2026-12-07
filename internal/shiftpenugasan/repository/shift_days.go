package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/jmoiron/sqlx"
	"mpp-be-consent/internal/platform/dbaccess"
	"mpp-be-consent/internal/shiftpenugasan/entity"
	"mpp-be-consent/pkg/apperror"
)

const allDaysSQL = "ARRAY[1,2,3,4,5,6,7]"
const dayNamesSQL = "ARRAY['Senin','Selasa','Rabu','Kamis','Jumat','Sabtu','Minggu']"

func (r Repository) CreateShiftDays(ctx context.Context, key string, v entity.ShiftDaysInput) (entity.ShiftDays, error) {
	p, err := dbaccess.RequireAdmin(ctx)
	if err != nil {
		return entity.ShiftDays{}, err
	}
	ids, names := orderedDays(v.Hari)
	var groupID string
	err = r.DB.GetContext(ctx, &groupID, `
        INSERT INTO shift_hari(id,kode_ipp,hari) VALUES($1,$2,$3)
        ON CONFLICT (kode_ipp,hari) DO NOTHING RETURNING id`, key, *p.KodeIPP, ids)
	if errors.Is(err, sql.ErrNoRows) {
		return entity.ShiftDays{}, apperror.Conflict("Grup dengan hari tersebut sudah ada pada IPP ini")
	}
	if err != nil {
		return entity.ShiftDays{}, err
	}
	return entity.ShiftDays{ID: groupID, ShiftDaysInput: entity.ShiftDaysInput{Hari: names}}, nil
}

func (r Repository) ListShiftDays(ctx context.Context) (json.RawMessage, error) {
	p, err := dbaccess.RequireAdmin(ctx)
	if err != nil {
		return nil, err
	}
	var out json.RawMessage
	err = r.DB.GetContext(ctx, &out, `SELECT COALESCE(jsonb_agg(to_jsonb(x) ORDER BY x.id),'[]'::jsonb)
        FROM (SELECT id, ARRAY(SELECT (`+dayNamesSQL+`)[d] FROM unnest(hari) d ORDER BY d) AS hari
        FROM shift_hari WHERE kode_ipp=$1) x`, *p.KodeIPP)
	return out, err
}

func shiftGroupDays(ctx context.Context, tx *sqlx.Tx, ipp, groupID string) ([]int32, error) {
	if groupID == "" {
		var hasGroups bool
		if err := tx.GetContext(ctx, &hasGroups, "SELECT EXISTS(SELECT 1 FROM shift_hari WHERE kode_ipp=$1)", ipp); err != nil {
			return nil, err
		}
		if hasGroups {
			return nil, apperror.BadRequest("shift_hari_id wajib diisi")
		}
		return []int32{1, 2, 3, 4, 5, 6, 7}, nil
	}
	var raw json.RawMessage
	if err := tx.GetContext(ctx, &raw, "SELECT to_json(hari) FROM shift_hari WHERE id=$1 AND kode_ipp=$2", groupID, ipp); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.NotFound("Grup hari shift tidak ditemukan pada IPP Anda")
		}
		return nil, err
	}
	var days []int32
	err := json.Unmarshal(raw, &days)
	return days, err
}

func orderedDays(days []string) ([]int32, []string) {
	ids := make([]int32, 0, len(days))
	names := make([]string, 0, len(days))
	for i, name := range entity.Days {
		for _, day := range days {
			if day == name {
				ids = append(ids, int32(i+1))
				names = append(names, name)
				break
			}
		}
	}
	return ids, names
}
