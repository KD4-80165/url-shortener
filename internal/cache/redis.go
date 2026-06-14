package cache

import (
	"context"
	"time"

	"github.com/KD4-80165/url-shortener/config"
)

const URLPrefix = "url:"

func SetURL(shortCode, longURL string, ttl time.Duration) error {
	key := URLPrefix + shortCode
	return config.Redis.Set(context.Background(), key, longURL, ttl).Err()
}

func GetURL(shortCode string) (string, error) {
	key := URLPrefix + shortCode
	return config.Redis.Get(context.Background(), key).Result()
}

func DeleteURL(shortCode string) error {
	key := URLPrefix + shortCode
	return config.Redis.Del(context.Background(), key).Err()
}

func SetRateLimit(key string, ttl time.Duration) (int64, error) {
	ctx := context.Background()
	count, err := config.Redis.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if count == 1 {
		config.Redis.Expire(ctx, key, ttl)
	}
	return count, nil
}
