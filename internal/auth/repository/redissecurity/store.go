// Package redissecurity implements transient auth state in Redis with atomic scripts.
package redissecurity

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"github.com/redis/go-redis/v9"
	"math"
	"mpp-be-consent/internal/auth/service"
	"mpp-be-consent/internal/platform/security/token"
	"mpp-be-consent/pkg/apperror"
	"strings"
	"time"
)

type Store struct {
	Client *redis.Client
	Prefix string
}

func New(client *redis.Client, prefix string) *Store {
	prefix = strings.TrimRight(prefix, ":")
	if prefix == "" {
		prefix = "mpp:auth:v1"
	}
	return &Store{client, prefix}
}
func unavailable() error {
	return apperror.Unavailable("Layanan autentikasi sementara tidak tersedia, silakan coba lagi")
}
func limited(ms int64) error {
	seconds := max(1, int(math.Ceil(float64(ms)/1000)))
	return &apperror.Error{Status: 429, Message: "Terlalu banyak percobaan login, coba setelah 5 menit", RetryAfter: seconds, Data: map[string]any{"retryAfterSeconds": seconds}}
}
func (s *Store) loginKeys(key string) []string {
	base := s.Prefix + ":{login:" + key + "}:"
	return []string{base + "state", base + "lock"}
}
func (s *Store) captchaKey(id, client string) string {
	return s.Prefix + ":{captcha:" + client + "}:entry:" + id
}

type challenge struct {
	Answer  string `json:"answer"`
	Expires int64  `json:"expires"`
}

var issueScript = redis.NewScript(`
local n=tonumber(redis.call('GET',KEYS[1]) or '0')
if n>=60 then return 0 end
if redis.call('EXISTS',KEYS[2])==1 then return -1 end
redis.call('SET',KEYS[2],ARGV[1],'PX',ARGV[2])
n=redis.call('INCR',KEYS[1]);if n==1 then redis.call('PEXPIRE',KEYS[1],300000) end
return 1`)

func (s *Store) SaveCaptcha(ctx context.Context, id, client, answer string, now, expiry time.Time) error {
	raw, err := json.Marshal(challenge{answer, expiry.UnixMilli()})
	if err != nil {
		return err
	}
	result, err := issueScript.Run(ctx, s.Client, []string{s.Prefix + ":{captcha:" + client + "}:issued", s.captchaKey(id, client)}, string(raw), max(1, expiry.Sub(now).Milliseconds())).Int()
	if err != nil {
		return unavailable()
	}
	if result == 0 {
		e := apperror.RateLimit("Terlalu banyak permintaan CAPTCHA, coba setelah 5 menit")
		e.RetryAfter = 300
		return e
	}
	if result != 1 {
		return unavailable()
	}
	return nil
}
func (s *Store) ConsumeCaptcha(ctx context.Context, id, client, answer string, now time.Time) error {
	raw, err := s.Client.GetDel(ctx, s.captchaKey(id, client)).Bytes()
	if err == redis.Nil {
		return apperror.BadRequest("CAPTCHA salah, kedaluwarsa, atau sudah digunakan")
	}
	if err != nil {
		return unavailable()
	}
	var c challenge
	if err = json.Unmarshal(raw, &c); err != nil {
		return unavailable()
	}
	if now.UnixMilli() >= c.Expires || subtle.ConstantTimeCompare([]byte(c.Answer), []byte(answer)) != 1 {
		return apperror.BadRequest("CAPTCHA salah, kedaluwarsa, atau sudah digunakan")
	}
	return nil
}

var beginScript = redis.NewScript(`
local untilms=tonumber(redis.call('HGET',KEYS[1],'until') or '0')
if untilms>0 and untilms<=tonumber(ARGV[1]) then redis.call('DEL',KEYS[1]);untilms=0 end
if untilms>tonumber(ARGV[1]) then return {2,untilms-tonumber(ARGV[1])} end
if redis.call('SET',KEYS[2],ARGV[2],'NX','PX',30000) then return {1,0} end
return {0,0}`)

func (s *Store) BeginLogin(ctx context.Context, key string, now time.Time) (service.LoginGuard, error) {
	value, err := token.Generate()
	if err != nil {
		return nil, err
	}
	wait, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for {
		result, err := beginScript.Run(wait, s.Client, s.loginKeys(key), now.UnixMilli(), value).Int64Slice()
		if err != nil {
			return nil, unavailable()
		}
		if result[0] == 2 {
			return nil, limited(result[1])
		}
		if result[0] == 1 {
			return &guard{store: s, keys: s.loginKeys(key), token: value}, nil
		}
		timer := time.NewTimer(20 * time.Millisecond)
		select {
		case <-wait.Done():
			timer.Stop()
			return nil, unavailable()
		case <-timer.C:
		}
	}
}

type guard struct {
	store *Store
	keys  []string
	token string
}

var updateScript = redis.NewScript(`
if redis.call('GET',KEYS[2])~=ARGV[1] then return {-1,0} end
local now=tonumber(ARGV[2]);local untilms=tonumber(redis.call('HGET',KEYS[1],'until') or '0')
if untilms>now then return {2,untilms-now} end
local f=tonumber(redis.call('HGET',KEYS[1],'f') or '0');local s=tonumber(redis.call('HGET',KEYS[1],'s') or '0')
if ARGV[3]=='success' then
 if redis.call('HGET',KEYS[1],'last')==ARGV[1] then return {1,0} end
 redis.call('HSET',KEYS[1],'prev_f',f,'prev_s',s,'last',ARGV[1]);f=0;s=s+1
else
 if redis.call('HGET',KEYS[1],'last_failure')==ARGV[1] then return {1,0} end
 redis.call('HSET',KEYS[1],'last_failure',ARGV[1]);f=f+1
end
redis.call('HSET',KEYS[1],'f',f,'s',s,'until',0)
if f>=3 or s>=3 then
 redis.call('HSET',KEYS[1],'until',now+300000);redis.call('PEXPIRE',KEYS[1],300000)
 if ARGV[3]=='failure' then return {2,300000} end
else redis.call('PERSIST',KEYS[1]) end
return {1,0}`)

func (g *guard) update(ctx context.Context, now time.Time, kind string) error {
	result, err := updateScript.Run(ctx, g.store.Client, g.keys, g.token, now.UnixMilli(), kind).Int64Slice()
	if err != nil {
		return unavailable()
	}
	if result[0] == 2 {
		return limited(result[1])
	}
	if result[0] != 1 {
		return unavailable()
	}
	return nil
}
func (g *guard) Failure(ctx context.Context, now time.Time) error {
	return g.update(ctx, now, "failure")
}
func (g *guard) Success(ctx context.Context, now time.Time) error {
	return g.update(ctx, now, "success")
}

var refundScript = redis.NewScript(`
if redis.call('GET',KEYS[2])~=ARGV[1] or redis.call('HGET',KEYS[1],'last')~=ARGV[1] then return 0 end
local f=tonumber(redis.call('HGET',KEYS[1],'prev_f') or '0');local s=tonumber(redis.call('HGET',KEYS[1],'prev_s') or '0')
redis.call('DEL',KEYS[1])
if f>0 or s>0 then redis.call('HSET',KEYS[1],'f',f,'s',s,'until',0) end
return 1`)

func (g *guard) Refund(ctx context.Context) error {
	if _, err := refundScript.Run(ctx, g.store.Client, g.keys, g.token).Result(); err != nil {
		return unavailable()
	}
	return nil
}

var closeScript = redis.NewScript(`if redis.call('GET',KEYS[1])==ARGV[1] then return redis.call('DEL',KEYS[1]) end return 0`)

func (g *guard) Close(ctx context.Context) error {
	if _, err := closeScript.Run(ctx, g.store.Client, []string{g.keys[1]}, g.token).Result(); err != nil {
		return unavailable()
	}
	return nil
}
