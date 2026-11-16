package testsupport

import (
	"context"
	"github.com/redis/go-redis/v9"
	"mpp-be-consent/internal/auth/repository/redissecurity"
	"mpp-be-consent/internal/platform/security/token"
	"os"
	"testing"
	"time"
)

func Redis(t *testing.T) *redissecurity.Store {
	t.Helper()
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		t.Skip("TEST_REDIS_URL required")
	}
	options, err := redis.ParseURL(url)
	if err != nil {
		t.Fatal("Invalid TEST_REDIS_URL")
	}
	options.MaxRetries = -1
	options.DialTimeout = 500 * time.Millisecond
	options.ReadTimeout = 500 * time.Millisecond
	options.WriteTimeout = 500 * time.Millisecond
	client := redis.NewClient(options)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err = client.Ping(ctx).Err(); err != nil {
		t.Fatal("TEST_REDIS_URL unavailable")
	}
	id, err := token.Generate()
	if err != nil {
		t.Fatal(err)
	}
	prefix := "mpp:test:" + id
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		var cursor uint64
		for {
			keys, next, err := client.Scan(ctx, cursor, prefix+":*", 100).Result()
			if err != nil {
				t.Error("Redis test cleanup failed")
				break
			}
			if len(keys) > 0 {
				if err = client.Del(ctx, keys...).Err(); err != nil {
					t.Error("Redis test cleanup failed")
				}
			}
			cursor = next
			if cursor == 0 {
				break
			}
		}
		client.Close()
	})
	return redissecurity.New(client, prefix)
}
