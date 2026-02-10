package ratelimiter

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)


type FixedWindowLimiter struct {
	client *redis.Client
}
func NewFixedWindowLimiter(client *redis.Client) *FixedWindowLimiter {
	return &FixedWindowLimiter{
		client: client,
	}
}

func (f *FixedWindowLimiter) Allow(
	ctx context.Context,
	identifier string,
	config Config,
) (Result, error) {
	return f.AllowN(ctx, identifier, 1, config)
}
func (f *FixedWindowLimiter) AllowN(
	ctx context.Context,
	identifier string,
	n int,
	config Config,
) (Result, error) {

	now := time.Now()
	window := now.Truncate(config.Window)

	prefix := config.Prefix
	if prefix == "" {
		prefix = "ratelimit"
	}

	key := fmt.Sprintf(
		"%s:fixed:%s:%d",
		prefix,
		identifier,
		window.Unix(),
	)

	pipe := f.client.TxPipeline()

	incrCmd := pipe.IncrBy(ctx, key, int64(n))
	pipe.ExpireNX(ctx, key, config.Window+time.Second)

	if _, err := pipe.Exec(ctx); err != nil {
		return Result{}, fmt.Errorf("redis pipeline failed: %w", err)
	}

	count := incrCmd.Val()

	maxAllowed := config.Limit + config.Burst
	remaining := maxAllowed - int(count)
	if remaining < 0 {
		remaining = 0
	}

	resetAt := window.Add(config.Window)

	result := Result{
		Allowed:    count <= int64(maxAllowed),
		Limit:      maxAllowed,
		Remaining:  remaining,
		ResetAt:    resetAt,
		RetryAfter: time.Until(resetAt),
	}

	return result, nil
}
func (f *FixedWindowLimiter) Reset(
	ctx context.Context,
	identifier string,
	config Config,
) error {
	now := time.Now()
	window := now.Truncate(config.Window)

	prefix := config.Prefix
	if prefix == "" {
		prefix = "ratelimit"
	}

	key := fmt.Sprintf("%s:fixed:%s:%d", prefix, identifier, window.Unix())

	return f.client.Del(ctx, key).Err()
}

