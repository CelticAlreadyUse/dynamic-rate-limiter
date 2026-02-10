package ratelimiter

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type HybridLimiter struct {
	client *redis.Client
	script *redis.Script
}

func NewHybridLimiter(client *redis.Client) *HybridLimiter {
	luaScript := redis.NewScript(`
	-- KEYS[1] = token bucket key
	-- KEYS[2] = fixed window key

	-- ARGV:
	-- 1 = now (ns)
	-- 2 = rate_per_ns
	-- 3 = capacity
	-- 4 = limit (fixed window)
	-- 5 = window_seconds
	-- 6 = requested tokens

	local bucketKey = KEYS[1]
	local windowKey = KEYS[2]

	local now = tonumber(ARGV[1])
	local rate = tonumber(ARGV[2])
	local capacity = tonumber(ARGV[3])
	local limit = tonumber(ARGV[4])
	local windowSeconds = tonumber(ARGV[5])
	local requested = tonumber(ARGV[6])

	local bucket = redis.call("HGETALL", bucketKey)
	local tokens, lastRefill

	if next(bucket) == nil then
		tokens = capacity
		lastRefill = now
	else
		for i = 1, #bucket, 2 do
			if bucket[i] == "tokens" then tokens = tonumber(bucket[i+1]) end
			if bucket[i] == "last_refill" then lastRefill = tonumber(bucket[i+1]) end
		end
	end

	if tokens == nil then tokens = capacity end
	if lastRefill == nil then lastRefill = now end

	local elapsed = now - lastRefill
	tokens = tokens + (elapsed * rate)
	if tokens > capacity then tokens = capacity end

	if tokens < requested then
		local ttl = redis.call("TTL", windowKey)
		if ttl < 0 then ttl = windowSeconds end
		return {0, tokens, ttl}
	end

	local current = redis.call("INCR", windowKey)
	if current == 1 then redis.call("EXPIRE", windowKey, windowSeconds) end

	if current > limit then
		redis.call("DECR", windowKey)
		local ttl = redis.call("TTL", windowKey)
		if ttl < 0 then ttl = windowSeconds end
		return {0, tokens, ttl}
	end

	tokens = tokens - requested
	redis.call("HSET", bucketKey, "tokens", tokens, "last_refill", now)
	redis.call("EXPIRE", bucketKey, windowSeconds)

	local ttl = redis.call("TTL", windowKey)
	if ttl < 0 then ttl = windowSeconds end

	return {1, tokens, ttl}
	`)

	return &HybridLimiter{
		client: client,
		script: luaScript,
	}
}

func (h *HybridLimiter) Allow(
	ctx context.Context,
	identifier string,
	config Config,
) (Result, error) {
	return h.AllowN(ctx, identifier, 1, config)
}

func (h *HybridLimiter) AllowN(
	ctx context.Context,
	identifier string,
	n int,
	config Config,
) (Result, error) {
	
	if identifier == "" {
		return Result{}, fmt.Errorf("identifier cannot be empty")
	}

	now := time.Now().UnixMilli()
	prefix := config.Prefix
	if prefix == "" {
		prefix = "ratelimit"
	}

	bucketKey := fmt.Sprintf("%s:bucket:%s", prefix, identifier)
	windowKey := fmt.Sprintf("%s:window:%s", prefix, identifier)

	capacity := float64(config.Limit + config.Burst)
	ratePerMs := float64(config.Limit) / float64(config.Window.Milliseconds())
	
	res, err := h.script.Run(
		ctx,
		h.client,
		[]string{bucketKey, windowKey},
		now,
		ratePerMs,
		capacity,
		config.Limit,
		int(config.Window.Seconds()),
		n,
	).Result()

	if err != nil {
		return Result{}, err
	}

	values := res.([]interface{})

	allowed := values[0].(int64) == 1

	var remaining int
	switch v := values[1].(type) {
	case int64:
		remaining = int(v)
	case float64:
		remaining = int(v)
	default:
		remaining = 0
	}

	ttlSec := int64(0)
	switch v := values[2].(type) {
	case int64:
		ttlSec = v
	case float64:
		ttlSec = int64(v)
	}

	return Result{
		Allowed:    allowed,
		Limit:      int(capacity),
		Remaining:  remaining,
		ResetAt:    time.Now().Add(time.Duration(ttlSec) * time.Second),
		RetryAfter: time.Duration(ttlSec) * time.Second,
	}, nil
}

func (h *HybridLimiter) Reset(
	ctx context.Context,
	identifier string,
	config Config,
) error {

	prefix := config.Prefix
	if prefix == "" {
		prefix = "ratelimit"
	}

	bucketKey := fmt.Sprintf("%s:bucket:%s", prefix, identifier)
	windowKey := fmt.Sprintf("%s:window:%s", prefix, identifier)

	return h.client.Del(ctx, bucketKey, windowKey).Err()
}
