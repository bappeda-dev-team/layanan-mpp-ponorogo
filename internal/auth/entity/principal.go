package entity

import (
	"context"
	"mpp-be-consent/pkg/apperror"
	"time"
)

type Role string

const (
	SuperAdmin Role = "super_admin"
	AdminIPP   Role = "admin_ipp"
	Operator   Role = "operator"
	Masyarakat Role = "masyarakat"
)

type Principal struct {
	NamaIPP     string  `json:"-"`
	ID          string  `json:"id"`
	Nama        string  `json:"nama"`
	Email       string  `json:"email,omitempty"`
	Role        Role    `json:"role"`
	KodeIPP     *string `json:"kode_ipp"`
	SessionID   string  `json:"-"`
	PenugasanID *string `json:"penugasan_id,omitempty"`
}
type ctxKey struct{}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}
func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(ctxKey{}).(Principal)
	return p, ok
}
func Require(ctx context.Context, role Role) (Principal, error) {
	p, ok := FromContext(ctx)
	if !ok {
		return p, apperror.Unauthorized("Authentication required")
	}
	if p.Role != role {
		return p, apperror.Forbidden("Role tidak memiliki izin")
	}
	return p, nil
}
func Manager(ctx context.Context) (bool, string) {
	p, ok := FromContext(ctx)
	if !ok {
		return false, ""
	}
	if p.Role == SuperAdmin {
		return true, ""
	}
	if p.Role == AdminIPP && p.KodeIPP != nil {
		return true, *p.KodeIPP
	}
	return false, ""
}

type Account struct {
	Principal
	PasswordHash string
	Aktif        bool
}
type OperatorLoginDetails struct {
	NIP     *string
	IPP     string
	Shift   string
	Tanggal string
	Mulai   time.Time
	Selesai time.Time
}
type LoginResult struct {
	Operator    *OperatorLoginDetails `json:"-"`
	AccessToken string                `json:"access_token"`
	TokenType   string                `json:"token_type"`
	ExpiresAt   time.Time             `json:"expires_at"`
	User        Principal             `json:"user"`
	LoketID     *string               `json:"loket_id"`
	NomorLoket  *string               `json:"nomor_loket"`
	JamMasuk    *time.Time            `json:"jam_masuk"`
}

func Public(ctx context.Context) context.Context { return context.WithValue(ctx, ctxKey{}, nil) }
