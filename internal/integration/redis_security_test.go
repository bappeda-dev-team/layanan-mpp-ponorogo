package integration

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	id "mpp-be-consent/internal/auth/entity"
	ih "mpp-be-consent/internal/auth/handler"
	ii "mpp-be-consent/internal/auth/repository"
	"mpp-be-consent/internal/auth/repository/redissecurity"
	ia "mpp-be-consent/internal/auth/service"
	le "mpp-be-consent/internal/loket/entity"
	pe "mpp-be-consent/internal/pegawai/entity"
	"mpp-be-consent/internal/platform/security/hashing"
	se "mpp-be-consent/internal/shiftpenugasan/entity"
	"mpp-be-consent/internal/testsupport"
	"mpp-be-consent/pkg/apiresponse"
	"mpp-be-consent/pkg/apperror"
)

func TestRedisUnavailableFailsClosed(t *testing.T) {
	s := setup(t)
	options := *s.security.Client.Options()
	client := redis.NewClient(&options)
	client.Close()
	s.auth.Security = redissecurity.New(client, s.security.Prefix)
	r := gin.New()
	ih.Handler{Service: s.auth, Basic: s.basic}.Register(r)
	key, answer := s.captcha("192.0.2.1")
	payload, _ := json.Marshal(map[string]string{"email": s.admin.Email, "password": testsupport.Password, "captcha_id": key, "captcha_answer": answer})
	for _, endpoint := range []struct{ method, path string }{{"GET", "/api/v1/auth/captcha"}, {"POST", "/api/v1/auth/login"}} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(endpoint.method, endpoint.path, strings.NewReader(string(payload)))
		req.SetBasicAuth(s.basic.Username, s.basic.Password)
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != 503 || !strings.Contains(w.Body.String(), `"statusCode":503`) {
			t.Fatalf("Redis failure: %d %s", w.Code, w.Body.String())
		}
	}
	var n int
	for _, table := range []string{"auth_sessions", "absensi"} {
		if err := s.db.Get(&n, "SELECT count(*) FROM "+table); err != nil || n != 0 {
			t.Fatal("Redis outage wrote SQL state", table, err)
		}
	}
}

type closeOnSuccessStore struct {
	ia.SecurityStore
	client *redis.Client
}
type closeOnSuccessGuard struct {
	ia.LoginGuard
	client *redis.Client
}

func (s closeOnSuccessStore) BeginLogin(ctx context.Context, key string, now time.Time) (ia.LoginGuard, error) {
	g, err := s.SecurityStore.BeginLogin(ctx, key, now)
	if err != nil {
		return nil, err
	}
	return closeOnSuccessGuard{g, s.client}, nil
}
func (g closeOnSuccessGuard) Success(ctx context.Context, now time.Time) error {
	g.client.Close()
	return g.LoginGuard.Success(ctx, now)
}

func TestRedisFailureBeforeCommitRollsBackOperator(t *testing.T) {
	s := setup(t)
	work := newWorkforceServices(s.db)
	ctx := actorCtx(s.admin)
	op, err := work.CreateEmployee(ctx, pe.OperatorInput{Nama: "Redis Operator", Email: "redis-operator@mpp.local", Password: testsupport.Password})
	if err != nil {
		t.Fatal(err)
	}
	loket, err := work.CreateLoket(ctx, le.LoketInput{KodeGerai: "G01", Nomor: "Redis"})
	if err != nil {
		t.Fatal(err)
	}
	shift, err := work.CreateShift(ctx, se.ShiftInput{Nama: "Redis shift", Mulai: "07:00", Selesai: "09:00"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = work.Assign(ctx, se.AssignmentInput{PegawaiID: op.ID, LoketID: loket.ID, ShiftID: shift.ID, Hari: []string{"Senin"}}); err != nil {
		t.Fatal(err)
	}
	first, err := s.serviceLogin(context.Background(), op.Email, testsupport.Password, "fault-client")
	if err != nil {
		t.Fatal(err)
	}
	options := *s.security.Client.Options()
	client := redis.NewClient(&options)
	defer client.Close()
	store := redissecurity.New(client, s.security.Prefix)
	s.auth.Security = closeOnSuccessStore{store, client}
	_, err = s.serviceLogin(context.Background(), op.Email, testsupport.Password, "fault-client")
	var known *apperror.Error
	if !errors.As(err, &known) || known.Status != 503 {
		t.Fatal("must fail with 503", err)
	}
	// The staged session replacement and attendance change were rolled back.
	if _, err = s.auth.Authenticate(context.Background(), first.AccessToken); err != nil {
		t.Fatal("prior token was revoked", err)
	}
	var n int
	if err = s.db.Get(&n, "SELECT count(*) FROM auth_sessions"); err != nil || n != 1 {
		t.Fatal("failed login created session")
	}
	if err = s.db.Get(&n, "SELECT count(*) FROM absensi"); err != nil || n != 1 {
		t.Fatal("failed login changed attendance count")
	}
	var entered time.Time
	if err = s.db.Get(&entered, "SELECT jam_masuk FROM absensi"); err != nil || !entered.Equal(*first.JamMasuk) {
		t.Fatal("failed login changed attendance")
	}
}

type commitErrorRepo struct{ ii.Repository }

func (r commitErrorRepo) StartSession(ctx context.Context, account id.Account, key, hash string, now, expiry time.Time, gate func(context.Context) error) (id.LoginResult, error) {
	if err := gate(ctx); err != nil {
		return id.LoginResult{}, err
	}
	return id.LoginResult{}, errors.New("simulated database commit failure")
}
func TestRedisSuccessCounterCompensatesDBFailure(t *testing.T) {
	s := setup(t)
	_, err := s.serviceLogin(context.Background(), s.admin.Email, "wrong", "refund-client")
	var known *apperror.Error
	if !errors.As(err, &known) || known.Status != 401 {
		t.Fatal(err)
	}
	s.auth.Repo = commitErrorRepo{ii.Repository{DB: s.db}}
	if _, err = s.serviceLogin(context.Background(), s.admin.Email, testsupport.Password, "refund-client"); err == nil {
		t.Fatal("expected commit error")
	}
	var failures int
	if err = s.redisFailures(&failures); err != nil || failures != 1 {
		t.Fatal("failure count not restored", err)
	}
	keys, err := s.security.Client.Keys(context.Background(), s.security.Prefix+":{login:*}:state").Result()
	if err != nil {
		t.Fatal(err)
	}
	count, err := s.security.Client.HGet(context.Background(), keys[0], "s").Int()
	if err != nil || count != 0 {
		t.Fatal("failed DB commit counted as success")
	}
}

func TestRedisLegacyCooldownImport(t *testing.T) {
	s := setup(t)
	key := hashing.Digest("192.0.2.1\x00" + s.admin.Email)
	if _, err := s.db.Exec("INSERT INTO auth_login_limit(key_hash,window_at,attempts,failure_count,success_count,blocked_until) VALUES($1,$2,1,3,0,$3)", key, s.now, s.now.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := s.security.ImportLoginState(context.Background(), s.db, s.now); err != nil {
		t.Fatal(err)
	}
	guard, err := s.security.BeginLogin(context.Background(), key, s.now)
	if guard != nil {
		guard.Close(context.Background())
	}
	var known *apperror.Error
	if !errors.As(err, &known) || known.Status != 429 {
		t.Fatal("active legacy block lost", err)
	}
	keys, err := s.security.Client.Keys(context.Background(), s.security.Prefix+":{login:*}:state").Result()
	if err != nil || len(keys) != 1 {
		t.Fatal(err)
	}
	ttl, err := s.security.Client.PTTL(context.Background(), keys[0]).Result()
	if err != nil || ttl <= 0 || ttl > 5*time.Minute {
		t.Fatal("incorrect imported TTL", ttl, err)
	}
	s.now = s.now.Add(5 * time.Minute)
	guard, err = s.security.BeginLogin(context.Background(), key, s.now)
	if err != nil {
		t.Fatal(err)
	}
	guard.Close(context.Background())
	if err = s.security.ImportLoginState(context.Background(), s.db, s.now); err != nil {
		t.Fatal(err)
	}
	var n int
	if err = s.redisFailures(&n); err != nil || n != 0 {
		t.Fatal("legacy state imported twice", err)
	}
	if err = s.db.Get(&n, "SELECT failure_count FROM auth_login_limit"); err != nil || n != 3 {
		t.Fatal("legacy SQL state mutated")
	}
}

func TestUnavailableEnvelope(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	apiresponse.Fail(c, apperror.Unavailable("Layanan autentikasi sementara tidak tersedia, silakan coba lagi"))
	if w.Code != 503 || !strings.Contains(w.Body.String(), `"success":false`) {
		t.Fatal(w.Body.String())
	}
}
