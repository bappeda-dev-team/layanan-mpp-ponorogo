package redissecurity

import (
	"context"
	"database/sql"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
	"time"
)

var importScript = redis.NewScript(`
if redis.call('EXISTS',KEYS[1])==1 then return 0 end
redis.call('HSET',KEYS[1],'f',ARGV[1],'s',ARGV[2],'until',ARGV[3])
if tonumber(ARGV[3])>0 then redis.call('PEXPIRE',KEYS[1],ARGV[4]) end
return 1`)

// ImportLoginState preserves existing cooldowns once per namespace. Legacy SQL rows remain untouched.
func (s *Store) ImportLoginState(ctx context.Context, db *sqlx.DB, now time.Time) error {
	marker := s.Prefix + ":postgres-login-cutover-v1"
	exists, err := s.Client.Exists(ctx, marker).Result()
	if err != nil {
		return unavailable()
	}
	if exists > 0 {
		return nil
	}
	rows, err := db.QueryxContext(ctx, "SELECT key_hash,failure_count,success_count,blocked_until,window_at FROM auth_login_limit")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var f, n int
		var until sql.NullTime
		var window time.Time
		if err = rows.Scan(&key, &f, &n, &until, &window); err != nil {
			return err
		}
		var expiry int64
		if until.Valid {
			end := until.Time
			if maximum := window.Add(5 * time.Minute); end.After(maximum) {
				end = maximum
			}
			if !now.Before(end) {
				continue
			}
			expiry = end.UnixMilli()
		}
		if f == 0 && n == 0 && expiry == 0 {
			continue
		}
		if _, err = importScript.Run(ctx, s.Client, []string{s.loginKeys(key)[0]}, f, n, expiry, max(1, expiry-now.UnixMilli())).Result(); err != nil {
			return unavailable()
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if err = s.Client.Set(ctx, marker, "done", 0).Err(); err != nil {
		return unavailable()
	}
	return nil
}
