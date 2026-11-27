package service

import (
	"context"
	"mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/platform/security/hashing"
	opaque "mpp-be-consent/internal/platform/security/token"
	"mpp-be-consent/pkg/apperror"
	"strings"
	"time"
)

type Repository interface {
	Account(context.Context, string) (entity.Account, error)
	StartSession(context.Context, entity.Account, string, string, time.Time, time.Time, func(context.Context) error) (entity.LoginResult, error)
	Authenticate(context.Context, string, time.Time) (entity.Principal, error)
	Logout(context.Context, entity.Principal, time.Time) error
	OperatorContext(context.Context, entity.Principal, time.Time) (any, error)
}
type Passwords interface {
	Hash(string) (string, error)
	Verify(string, string) bool
}
type Service struct {
	Security  SecurityStore
	Repo      Repository
	Passwords Passwords
	Now       func() time.Time
	TTL       time.Duration
}

func (s Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}
func (s Service) Login(ctx context.Context, email, password, client, captchaID, captchaAnswer string) (entity.LoginResult, error) {
	var out entity.LoginResult
	email = strings.ToLower(strings.TrimSpace(email))
	if len(email) > 254 || len(password) > 72 || email == "" || password == "" {
		return out, apperror.Unauthorized("Email atau password tidak valid")
	}
	now := s.now()
	key := hashing.Digest(client + "\x00" + email)
	if s.Security == nil {
		return out, apperror.Unavailable("Layanan autentikasi sementara tidak tersedia, silakan coba lagi")
	}
	guard, err := s.Security.BeginLogin(ctx, key, now)
	if err != nil {
		return out, err
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = guard.Close(cleanup)
	}()
	if err := s.VerifyCaptcha(ctx, client, captchaID, captchaAnswer, now); err != nil {
		return out, err
	}
	account, err := s.Repo.Account(ctx, email)
	if err != nil {
		return out, err
	}
	if !s.Passwords.Verify(account.PasswordHash, password) || !account.Aktif {
		if err := guard.Failure(ctx, now); err != nil {
			return out, err
		}
		return out, apperror.Unauthorized("Email atau password tidak valid")
	}
	token, err := opaque.Generate()
	if err != nil {
		return out, err
	}
	id, err := opaque.Generate()
	if err != nil {
		return out, err
	}
	ttl := s.TTL
	if ttl <= 0 {
		ttl = 12 * time.Hour
	}
	account.Email = email
	out, err = s.Repo.StartSession(ctx, account, id, hashing.Digest(token), now, now.Add(ttl), func(commitCtx context.Context) error { return guard.Success(commitCtx, now) })
	if err != nil {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Second)
		_ = guard.Refund(cleanup)
		cancel()
		return out, err
	}

	if out.User.Role == entity.Operator {
		out.User.Email = email
	}
	out.AccessToken = token
	out.TokenType = "Bearer"
	return out, nil
}
func (s Service) Authenticate(ctx context.Context, token string) (entity.Principal, error) {
	if len(token) != 64 {
		return entity.Principal{}, apperror.Unauthorized("Token tidak valid atau kedaluwarsa")
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return s.Repo.Authenticate(ctx, hashing.Digest(token), s.now())
}
func (s Service) Logout(ctx context.Context, p entity.Principal) error {
	if p.Role == entity.Masyarakat {
		return apperror.Forbidden("Gunakan endpoint logout user")
	}
	return s.Repo.Logout(ctx, p, s.now())
}
func (s Service) OperatorContext(ctx context.Context) (any, error) {
	p, err := entity.Require(ctx, entity.Operator)
	if err != nil {
		return nil, err
	}
	return s.Repo.OperatorContext(ctx, p, s.now())
}
