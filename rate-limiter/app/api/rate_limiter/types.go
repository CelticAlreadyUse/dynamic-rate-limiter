package ratelimiter

import (
	"context"
	"time"
)

type RateLimiter interface {
	Allow(ctx context.Context, identifier string, config Config) (Result, error)
	AllowN(ctx context.Context, identifier string, n int, config Config) (Result, error)
	Reset(ctx context.Context, identifier string, config Config) error
}

type Config struct {
	Limit  int
	Burst  int
	Window time.Duration
	Prefix string
}

type Result struct {
	Allowed bool
	Limit int
	Remaining int
	RetryAfter time.Duration
	ResetAt time.Time
}
