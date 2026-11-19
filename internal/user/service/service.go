package service

import (
	"context"
	"encoding/json"
	auth "mpp-be-consent/internal/auth/entity"
	authservice "mpp-be-consent/internal/auth/service"
	"mpp-be-consent/internal/platform/security/hashing"
	"mpp-be-consent/internal/platform/security/token"
	"mpp-be-consent/internal/user/entity"
	"mpp-be-consent/pkg/apperror"
	"net/mail"
	"regexp"
	"strings"
	"time"
)

type Repository interface {
	Create(context.Context, string, entity.RegisterInput, string) (entity.User, error)
	Account(context.Context, string) (entity.Account, error)
	Session(context.Context, entity.Account, string, string, time.Time, time.Time, func(context.Context) error) (entity.User, error)
	Authenticate(context.Context, string, time.Time) (auth.Principal, error)
	Profile(context.Context, string) (entity.User, error)
	Logout(context.Context, string, string, time.Time) error
	History(context.Context, string) (json.RawMessage, error)
}
type Passwords interface {
	Hash(string) (string, error)
	Verify(string, string) bool
}
type Service struct {
	Repo      Repository
	Passwords Passwords
	Auth      authservice.Service
	Now       func() time.Time
}

func (s Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}
func (s Service) Register(ctx context.Context, v entity.RegisterInput, client string) (entity.User, error) {
	v.Nama = strings.TrimSpace(v.Nama)
	v.Alamat = strings.TrimSpace(v.Alamat)
	v.TempatLahir = strings.TrimSpace(v.TempatLahir)
	v.Email = strings.ToLower(strings.TrimSpace(v.Email))
	v.NomorTelepon = strings.TrimSpace(v.NomorTelepon)
	if v.NIK != nil {
		nik := strings.TrimSpace(*v.NIK)
		if nik == "" {
			v.NIK = nil
		} else if len(nik) != 16 || strings.Trim(nik, "0123456789") != "" {
			return entity.User{}, apperror.BadRequest("NIK harus tepat 16 digit angka")
		} else {
			v.NIK = &nik
		}
	}
	loc, _ := time.LoadLocation("Asia/Jakarta")
	birth, err := time.ParseInLocation("2006-01-02", v.TanggalLahir, loc)
	if err != nil || birth.Year() < 1 || birth.Format("2006-01-02") > s.now().In(loc).Format("2006-01-02") {
		return entity.User{}, apperror.BadRequest("Tanggal lahir tidak valid")
	}
	address, err := mail.ParseAddress(v.Email)
	if err != nil || address.Address != v.Email || len(v.Email) > 254 || v.Nama == "" || len(v.Nama) > 150 || v.Alamat == "" || len(v.Alamat) > 2000 || v.TempatLahir == "" || len(v.TempatLahir) > 150 || (v.JenisKelamin != "L" && v.JenisKelamin != "P") || len(v.Password) < 1 || len(v.Password) > 72 || !regexp.MustCompile(`^\+?[0-9]{8,15}$`).MatchString(v.NomorTelepon) {
		return entity.User{}, apperror.BadRequest("Data registrasi tidak valid; jenis_kelamin L/P, nomor telepon 8–15 digit, password 1–72 byte")
	}
	if err = s.Auth.VerifyCaptcha(ctx, client, v.CaptchaID, v.CaptchaAnswer, s.now()); err != nil {
		return entity.User{}, err
	}
	key, err := token.Generate()
	if err != nil {
		return entity.User{}, err
	}
	hash, err := s.Passwords.Hash(v.Password)
	if err != nil {
		return entity.User{}, err
	}
	return s.Repo.Create(ctx, key, v, hash)
}
func (s Service) Login(ctx context.Context, email, password, client, captchaID, answer string) (entity.Login, error) {
	var out entity.Login
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || len(email) > 254 || password == "" || len(password) > 72 {
		return out, apperror.Unauthorized("Email atau password tidak valid")
	}
	if s.Auth.Security == nil {
		return out, apperror.Unavailable("Layanan autentikasi sementara tidak tersedia, silakan coba lagi")
	}
	now := s.now()
	guard, err := s.Auth.Security.BeginLogin(ctx, hashing.Digest("user\x00"+client+"\x00"+email), now)
	if err != nil {
		return out, err
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = guard.Close(c)
	}()
	if err = s.Auth.VerifyCaptcha(ctx, client, captchaID, answer, now); err != nil {
		return out, err
	}
	a, err := s.Repo.Account(ctx, email)
	if err != nil {
		return out, err
	}
	if !s.Passwords.Verify(a.PasswordHash, password) || !a.Aktif {
		if err = guard.Failure(ctx, now); err != nil {
			return out, err
		}
		return out, apperror.Unauthorized("Email atau password tidak valid")
	}
	raw, err := token.Generate()
	if err != nil {
		return out, err
	}
	access := "usr_" + raw
	sid, err := token.Generate()
	if err != nil {
		return out, err
	}
	expiry := now.Add(12 * time.Hour)
	user, err := s.Repo.Session(ctx, a, sid, hashing.Digest(access), now, expiry, func(c context.Context) error { return guard.Success(c, now) })
	if err != nil {
		c, cancel := context.WithTimeout(context.Background(), time.Second)
		_ = guard.Refund(c)
		cancel()
		return out, err
	}
	user.Email = &email
	loc, _ := time.LoadLocation("Asia/Jakarta")
	return entity.Login{AccessToken: access, TokenType: "Bearer", ExpiresAt: expiry.In(loc), User: user}, nil
}
func (s Service) Authenticate(ctx context.Context, raw string) (auth.Principal, error) {
	if len(raw) != 68 || !strings.HasPrefix(raw, "usr_") {
		return auth.Principal{}, apperror.Unauthorized("Token user tidak valid")
	}
	return s.Repo.Authenticate(ctx, hashing.Digest(raw), s.now())
}
func (s Service) Profile(ctx context.Context) (entity.User, error) {
	p, err := auth.Require(ctx, auth.Masyarakat)
	if err != nil {
		return entity.User{}, err
	}
	return s.Repo.Profile(ctx, p.ID)
}
func (s Service) History(ctx context.Context) (json.RawMessage, error) {
	p, err := auth.Require(ctx, auth.Masyarakat)
	if err != nil {
		return nil, err
	}
	return s.Repo.History(ctx, p.ID)
}
func (s Service) Logout(ctx context.Context) error {
	p, err := auth.Require(ctx, auth.Masyarakat)
	if err != nil {
		return err
	}
	return s.Repo.Logout(ctx, p.ID, p.SessionID, s.now())
}
