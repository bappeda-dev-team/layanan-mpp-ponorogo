package service

import (
	"context"
	"encoding/base64"
	"mpp-be-consent/internal/auth/entity"
	"mpp-be-consent/internal/platform/pii"
	"mpp-be-consent/internal/platform/security/captcha"
	"mpp-be-consent/internal/platform/security/hashing"
	"mpp-be-consent/internal/platform/security/token"
	"mpp-be-consent/pkg/apperror"
	"strings"
	"time"
)

func (s Service) Captcha(ctx context.Context, client string) (entity.Captcha, error) {
	var out entity.Captcha
	if s.Security == nil {
		return out, apperror.Unavailable("Layanan autentikasi sementara tidak tersedia, silakan coba lagi")
	}
	answer, png, err := captcha.Generate()
	if err != nil {
		return out, err
	}
	key, err := token.Generate()
	if err != nil {
		return out, err
	}
	protector, err := pii.Load()
	if err != nil {
		return out, err
	}
	now := s.now()
	expiry := now.Add(5 * time.Minute)
	if err = s.Security.SaveCaptcha(ctx, key, hashing.Digest(client), protector.Hash("captcha", key+":"+answer), now, expiry); err != nil {
		return out, err
	}
	loc, _ := time.LoadLocation("Asia/Jakarta")
	return entity.Captcha{ID: key, Image: "data:image/png;base64," + base64.StdEncoding.EncodeToString(png), ExpiresAt: expiry.In(loc)}, nil
}
func (s Service) VerifyCaptcha(ctx context.Context, client, key, answer string, now time.Time) error {
	if s.Security == nil {
		return apperror.Unavailable("Layanan autentikasi sementara tidak tersedia, silakan coba lagi")
	}
	answer = strings.ToUpper(strings.TrimSpace(answer))
	if len(key) != 64 || len(answer) != 4 || strings.Trim(answer, captcha.Alphabet) != "" {
		return apperror.BadRequest("captcha_id dan captcha_answer 4 karakter wajib valid")
	}
	p, err := pii.Load()
	if err != nil {
		return err
	}
	return s.Security.ConsumeCaptcha(ctx, key, hashing.Digest(client), p.Hash("captcha", key+":"+answer), now)
}
