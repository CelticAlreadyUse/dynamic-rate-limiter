package ratelimiter

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/benbjohnson/clock"
	"github.com/redis/go-redis/v9"
)

const milliPrecision = 1000 

type TokenBucketLimiter struct {
	client *redis.Client
	clock  clock.Clock
}

func NewTokenBucketLimiter(client *redis.Client, clk clock.Clock) *TokenBucketLimiter {
	if clk == nil{
		clk = clock.New()
	}
	return &TokenBucketLimiter{
		client: client,
		clock:  clk,
	}
}

func (t *TokenBucketLimiter) Allow(
	ctx context.Context,
	identifier string,
	config Config,
) (Result, error) {
	return t.AllowN(ctx, identifier, 1, config)
}

func (t *TokenBucketLimiter) AllowN(
	ctx context.Context,
	identifier string,
	n int,
	config Config,
) (Result, error) {
	if identifier == "" {
		return Result{
			Allowed:   false,
			Limit:     config.Limit + config.Burst,
			Remaining: 0,
		}, fmt.Errorf("identifier cannot be empty")
	}

	if n <= 0 {
		return Result{
			Allowed:   false,
			Limit:     config.Limit + config.Burst,
			Remaining: 0,
		}, fmt.Errorf("n must be positive")
	}

	if config.Window <= 0 {
		return Result{}, fmt.Errorf("window must be positive")
	}

	now := t.clock.Now().UnixNano()

	prefix := config.Prefix
	if prefix == "" {
		prefix = "ratelimit"
	}

	key := fmt.Sprintf("%s:bucket:%s", prefix, identifier)

	
	tokensPerNanoNum   := int64(config.Limit)           
	tokensPerNanoDenom := config.Window.Nanoseconds()   
	capacity           := int64(config.Limit + config.Burst)
	capacityMilli      := capacity * milliPrecision

	
	data, err := t.client.HGetAll(ctx, key).Result()
	if err != nil && err != redis.Nil {
		return Result{}, err
	}
	
	var milliTokens  int64
	var lastRefillNs int64

	if len(data) == 0 {
		milliTokens = capacityMilli
		lastRefillNs = now
	} else {
		if str, ok := data["tokens"]; ok {
			milliTokens, _ = strconv.ParseInt(str, 10, 64)
		} else {
			milliTokens = capacityMilli
		}

		if str, ok := data["last_refill"]; ok {
			lastRefillNs, _ = strconv.ParseInt(str, 10, 64)
		} else {
			lastRefillNs = now
		}

		
		if milliTokens > capacityMilli {
			milliTokens = capacityMilli
		}
	}

	
	elapsedNs := now - lastRefillNs
	
	newLastRefill := lastRefillNs
	if elapsedNs > 0 {
		addedMilli := (elapsedNs * tokensPerNanoNum * milliPrecision) / tokensPerNanoDenom

		if addedMilli > 0 {
			milliTokens += addedMilli
			if milliTokens > capacityMilli {
				milliTokens = capacityMilli
			}

			consumedNs := (addedMilli * tokensPerNanoDenom) / (tokensPerNanoNum * milliPrecision)
			newLastRefill = lastRefillNs + consumedNs
		}
	}

	consumeMilli := int64(n) * milliPrecision
	allowed := milliTokens >= consumeMilli

	if allowed {
		milliTokens -= consumeMilli
	}
	
	pipe := t.client.TxPipeline()
	pipe.HSet(ctx, key, map[string]interface{}{
		"tokens":      milliTokens,
		"last_refill": newLastRefill,
	})
	
	pipe.Expire(ctx, key, config.Window*2)

	if _, err := pipe.Exec(ctx); err != nil {
		return Result{}, err
	}

	remainingTokens := int(milliTokens / milliPrecision)
	if remainingTokens < 0 {
		remainingTokens = 0
	}

	
	var retryAfter time.Duration
	if !allowed {
		deficitMilli := consumeMilli - milliTokens
		numerator := deficitMilli * tokensPerNanoDenom
		denominator := tokensPerNanoNum * milliPrecision
		waitNs := (numerator + denominator - 1) / denominator 
		retryAfter = time.Duration(waitNs)
	}

	return Result{
		Allowed:    allowed,
		Limit:      int(capacity),
		Remaining:  remainingTokens,
		ResetAt:    time.Unix(0, now).Add(config.Window),
		RetryAfter: retryAfter,
	}, nil
}

func (t *TokenBucketLimiter) Reset(
	ctx context.Context,
	identifier string,
	config Config,
) error {
	prefix := config.Prefix
	if prefix == "" {
		prefix = "ratelimit"
	}
	key := fmt.Sprintf("%s:bucket:%s", prefix, identifier)
	return t.client.Del(ctx, key).Err()
}