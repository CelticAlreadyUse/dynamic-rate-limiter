package ratelimiter

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/benbjohnson/clock"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTokenBucketTest(t *testing.T) (*TokenBucketLimiter, *clock.Mock, func()) {
	mr := miniredis.RunT(t)

	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	mockClock := clock.NewMock()

	limiter := NewTokenBucketLimiter(client, mockClock)

	cleanup := func() {
		client.Close()
		mr.Close()
	}

	return limiter, mockClock, cleanup
}

func TestTokenBucketLimiter_Allow_Success(t *testing.T) {
	limiter, _, cleanup := setupTokenBucketTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: time.Second,
		Prefix: "test",
	}

	
	result, err := limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)
	assert.Equal(t, 15, result.Limit)      
	assert.Equal(t, 14, result.Remaining)  
}

func TestTokenBucketLimiter_AllowN_Success(t *testing.T) {
	limiter, _, cleanup := setupTokenBucketTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: time.Second,
		Prefix: "test",
	}

	
	result, err := limiter.AllowN(ctx, "user1", 5, config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)
	assert.Equal(t, 10, result.Remaining) 
}

func TestTokenBucketLimiter_ExceedsCapacity(t *testing.T) {
	limiter, _, cleanup := setupTokenBucketTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  5,
		Burst:  5,
		Window: time.Second,
		Prefix: "test",
	}

	
	result, err := limiter.AllowN(ctx, "user1", 10, config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)
	assert.Equal(t, 0, result.Remaining)

	
	result, err = limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)
	assert.Greater(t, result.RetryAfter, time.Duration(0))
}

func TestTokenBucketLimiter_TokenRefill(t *testing.T) {
	limiter, mr, cleanup := setupTokenBucketTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  0,
		Window: time.Second, 
		Prefix: "test",
	}

	
	result, err := limiter.AllowN(ctx, "user1", 10, config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)
	assert.Equal(t, 0, result.Remaining)

	
	result, err = limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)

	
	mr.Add(500 * time.Millisecond)

	
	result, err = limiter.AllowN(ctx, "user1", 5, config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)
}

func TestTokenBucketLimiter_EmptyIdentifier(t *testing.T) {
	limiter, _, cleanup := setupTokenBucketTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: time.Second,
		Prefix: "test",
	}

	result, err := limiter.Allow(ctx, "", config)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "identifier cannot be empty")
	assert.False(t, result.Allowed)
}

func TestTokenBucketLimiter_NegativeN(t *testing.T) {
	limiter, _, cleanup := setupTokenBucketTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: time.Second,
		Prefix: "test",
	}

	result, err := limiter.AllowN(ctx, "user1", -1, config)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "n must be positive")
	assert.False(t, result.Allowed)
}

func TestTokenBucketLimiter_ZeroN(t *testing.T) {
	limiter, _, cleanup := setupTokenBucketTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: time.Second,
		Prefix: "test",
	}

	result, err := limiter.AllowN(ctx, "user1", 0, config)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "n must be positive")
	assert.False(t, result.Allowed)
}

func TestTokenBucketLimiter_InvalidWindow(t *testing.T) {
	limiter, _, cleanup := setupTokenBucketTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: 0,
		Prefix: "test",
	}

	_, err := limiter.AllowN(ctx, "user1", 1, config)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "window must be positive")
}

func TestTokenBucketLimiter_MultipleIdentifiers(t *testing.T) {
	limiter, _, cleanup := setupTokenBucketTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  5,
		Burst:  0,
		Window: time.Second,
		Prefix: "test",
	}

	
	result, err := limiter.AllowN(ctx, "user1", 5, config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)

	result, err = limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)

	
	result, err = limiter.AllowN(ctx, "user2", 5, config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)
}

func TestTokenBucketLimiter_Reset(t *testing.T) {
	limiter, _, cleanup := setupTokenBucketTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  5,
		Burst:  0,
		Window: time.Second,
		Prefix: "test",
	}

	
	result, err := limiter.AllowN(ctx, "user1", 5, config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)

	result, err = limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)

	
	err = limiter.Reset(ctx, "user1", config)
	require.NoError(t, err)

	
	result, err = limiter.AllowN(ctx, "user1", 5, config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)
}

func TestTokenBucketLimiter_DefaultPrefix(t *testing.T) {
	limiter, _, cleanup := setupTokenBucketTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: time.Second,
		
	}

	result, err := limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)
}

func TestTokenBucketLimiter_RetryAfter(t *testing.T) {
	limiter, _, cleanup := setupTokenBucketTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  0,
		Window: time.Second, 
		Prefix: "test",
	}

	
	result, err := limiter.AllowN(ctx, "user1", 10, config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)

	
	result, err = limiter.AllowN(ctx, "user1", 5, config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)

	
	expectedRetry := 500 * time.Millisecond
	assert.InDelta(t, expectedRetry.Nanoseconds(), result.RetryAfter.Nanoseconds(), float64(50*time.Millisecond.Nanoseconds()))
}

func TestTokenBucketLimiter_CapacityLimit(t *testing.T) {
	limiter, mr, cleanup := setupTokenBucketTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: time.Second,
		Prefix: "test",
	}

	
	result, err := limiter.AllowN(ctx, "user1", 10, config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)

	
	mr.Add(5 * time.Second)

	
	result, err = limiter.AllowN(ctx, "user1", 15, config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)
	assert.Equal(t, 0, result.Remaining)

	
	mr.Add(5 * time.Second)
	result, err = limiter.AllowN(ctx, "user1", 16, config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)
}

func TestTokenBucketLimiter_ConcurrentRequests(t *testing.T) {
	limiter, _, cleanup := setupTokenBucketTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  50,
		Burst:  50,
		Window: time.Second,
		Prefix: "test",
	}

	allowedCount := 0
	deniedCount := 0
	done := make(chan bool, 100)

	
	for i := 0; i < 100; i++ {
		go func() {
			result, err := limiter.Allow(ctx, "user1", config)
			assert.NoError(t, err)
			if result.Allowed {
				allowedCount++
			} else {
				deniedCount++
			}
			done <- true
		}()
	}

	
	for i := 0; i < 100; i++ {
		<-done
	}

	
	assert.InDelta(t, 100, allowedCount, 5)
}

func TestTokenBucketLimiter_SmoothRefill(t *testing.T) {
	limiter, mr, cleanup := setupTokenBucketTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  0,
		Window: time.Second, 
		Prefix: "test",
	}

	
	result, err := limiter.AllowN(ctx, "user1", 10, config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)

	
	mr.Add(100 * time.Millisecond)

	result, err = limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.True(t, result.Allowed, "Should allow 1 token after 100ms")

	
	result, err = limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)
}