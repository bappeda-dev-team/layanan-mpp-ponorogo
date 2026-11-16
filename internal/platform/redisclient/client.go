package redisclient

import (
	"errors"
	"github.com/redis/go-redis/v9"
	"os"
	"strconv"
	"time"
)

func FromEnv() (*redis.Client, error) {
	var options *redis.Options
	if url := os.Getenv("REDIS_URL"); url != "" {
		var err error
		options, err = redis.ParseURL(url)
		if err != nil {
			return nil, errors.New("REDIS_URL tidak valid")
		}
	} else {
		addr := os.Getenv("REDIS_ADDR")
		if addr == "" {
			return nil, errors.New("REDIS_URL atau REDIS_ADDR wajib diisi")
		}
		index := 0
		if value := os.Getenv("REDIS_DB"); value != "" {
			var err error
			index, err = strconv.Atoi(value)
			if err != nil || index < 0 {
				return nil, errors.New("REDIS_DB tidak valid")
			}
		}
		options = &redis.Options{Addr: addr, Username: os.Getenv("REDIS_USERNAME"), Password: os.Getenv("REDIS_PASSWORD"), DB: index}
	}
	options.DialTimeout = 500 * time.Millisecond
	options.ReadTimeout = 500 * time.Millisecond
	options.WriteTimeout = 500 * time.Millisecond
	options.MaxRetries = -1
	return redis.NewClient(options), nil
}
