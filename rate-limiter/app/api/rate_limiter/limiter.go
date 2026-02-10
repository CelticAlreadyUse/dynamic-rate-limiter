package ratelimiter

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type ConfigProvider interface {
	GetConfig(ctx context.Context, identifier string) (Config, error)
}

func NewRateLimiter(algo string, client *redis.Client) RateLimiter {
	switch algo {
	case "token_bucket":
		return NewTokenBucketLimiter(client, nil)
	case "fixed_window":
		return NewFixedWindowLimiter(client)
	case "hybrid":
		fallthrough
	default:
		return NewHybridLimiter(client)
	}
}

type RedisConfigProvider struct {
	client        *redis.Client
	defaultConfig Config
}

func NewRedisConfigProvider(client *redis.Client, defaultConfig Config) ConfigProvider {
	return &RedisConfigProvider{
		client:        client,
		defaultConfig: defaultConfig,
	}
}

func (r *RedisConfigProvider) GetConfig(ctx context.Context, identifier string) (Config, error) {
	prefix := r.defaultConfig.Prefix
	if prefix == "" {
		prefix = "ratelimit"
	}

	key := prefix + ":config:" + identifier

	result, err := r.client.HGetAll(ctx, key).Result()
	if err != nil {
		return Config{}, err
	}

	if len(result) == 0 {
		return r.defaultConfig, nil
	}

	limit, err := strconv.Atoi(result["limit"])
	if err != nil {
		return Config{}, err
	}

	burst, err := strconv.Atoi(result["burst"])
	if err != nil {
		return Config{}, err
	}

	windowSeconds, err := strconv.Atoi(result["window"])
	if err != nil {
		return Config{}, err
	}

	return Config{
		Limit:  limit,
		Burst:  burst,
		Window: time.Duration(windowSeconds) * time.Second,
		Prefix: prefix,
	}, nil
}