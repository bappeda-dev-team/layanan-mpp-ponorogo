package redisclient

import (
	"strings"
	"testing"
	"time"
)

func TestFromEnv(t *testing.T) {
	// No parallel subtests: each case changes process environment variables.
	for _, tt := range []struct {
		name                     string
		env                      map[string]string
		addr, username, password string
		db                       int
		tls                      bool
		wantError                string
	}{
		{name: "compose URL", env: map[string]string{"REDIS_URL": "redis://redis:6379/0"}, addr: "redis:6379"},
		{name: "URL credentials and database", env: map[string]string{"REDIS_URL": "redis://operator:p%40ss%3Aword@redis:6379/2"}, addr: "redis:6379", username: "operator", password: "p@ss:word", db: 2},
		{name: "TLS URL", env: map[string]string{"REDIS_URL": "rediss://redis:6380/1"}, addr: "redis:6380", db: 1, tls: true},
		{name: "URL overrides fallback", env: map[string]string{"REDIS_URL": "redis://redis:6379/3", "REDIS_ADDR": "other:6380", "REDIS_DB": "invalid", "REDIS_USERNAME": "ignored", "REDIS_PASSWORD": "ignored"}, addr: "redis:6379", db: 3},
		{name: "address defaults to database zero", env: map[string]string{"REDIS_ADDR": "redis:6379"}, addr: "redis:6379"},
		{name: "address credentials and database", env: map[string]string{"REDIS_ADDR": "redis:6379", "REDIS_USERNAME": "operator", "REDIS_PASSWORD": "p@ss:word", "REDIS_DB": "4"}, addr: "redis:6379", username: "operator", password: "p@ss:word", db: 4},
		{name: "missing configuration", wantError: "REDIS_URL atau REDIS_ADDR wajib diisi"},
		{name: "invalid URL does not fall back", env: map[string]string{"REDIS_URL": "https://operator:secret@redis:6379", "REDIS_ADDR": "redis:6379"}, wantError: "REDIS_URL tidak valid"},
		{name: "invalid URL database", env: map[string]string{"REDIS_URL": "redis://redis:6379/invalid"}, wantError: "REDIS_URL tidak valid"},
		{name: "negative fallback database", env: map[string]string{"REDIS_ADDR": "redis:6379", "REDIS_DB": "-1"}, wantError: "REDIS_DB tidak valid"},
		{name: "non numeric fallback database", env: map[string]string{"REDIS_ADDR": "redis:6379", "REDIS_DB": "one"}, wantError: "REDIS_DB tidak valid"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range []string{"REDIS_URL", "REDIS_ADDR", "REDIS_DB", "REDIS_USERNAME", "REDIS_PASSWORD"} {
				t.Setenv(key, tt.env[key])
			}
			client, err := FromEnv()
			if tt.wantError != "" {
				if client != nil {
					_ = client.Close()
					t.Fatal("invalid configuration returned a client")
				}
				if err == nil || err.Error() != tt.wantError {
					t.Fatalf("expected safe error %q, got %v", tt.wantError, err)
				}
				if strings.Contains(err.Error(), "secret") {
					t.Fatal("configuration error exposed password")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = client.Close() })
			opts := client.Options()
			if opts.Addr != tt.addr || opts.Username != tt.username || opts.Password != tt.password || opts.DB != tt.db {
				t.Fatal("unexpected Redis connection settings")
			}
			if (opts.TLSConfig != nil) != tt.tls {
				t.Fatalf("TLS enabled = %v, want %v", opts.TLSConfig != nil, tt.tls)
			}
			if opts.DialTimeout != 500*time.Millisecond || opts.ReadTimeout != 500*time.Millisecond || opts.WriteTimeout != 500*time.Millisecond {
				t.Fatal("Redis operations must have bounded timeouts")
			}
			// go-redis normalizes MaxRetries=-1 to zero when constructing the client.
			if opts.MaxRetries != 0 {
				t.Fatalf("unexpected retries: %d", opts.MaxRetries)
			}
		})
	}
}
