package ratelimiter

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupFixedWindowTest(t *testing.T) (*FixedWindowLimiter, *miniredis.Miniredis, func()) {
	mr := miniredis.RunT(t)
	
	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	limiter := NewFixedWindowLimiter(client)

	cleanup := func() {
		client.Close()
		mr.Close()
	}

	return limiter, mr, cleanup
}

func TestFixedWindowLimiter_Allow_Success(t *testing.T) {
	limiter, _, cleanup := setupFixedWindowTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: time.Minute,
		Prefix: "test",
	}

	
	result, err := limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)
	assert.Equal(t, 15, result.Limit)      
	assert.Equal(t, 14, result.Remaining)  
}

func TestFixedWindowLimiter_Allow_ExceedsLimit(t *testing.T) {
	limiter, _, cleanup := setupFixedWindowTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  2,
		Burst:  1,
		Window: time.Minute,
		Prefix: "test",
	}

	
	for i := 0; i < 3; i++ {
		result, err := limiter.Allow(ctx, "user1", config)
		require.NoError(t, err)
		assert.True(t, result.Allowed)
	}

	
	result, err := limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)
	assert.Equal(t, 0, result.Remaining)
}

func TestFixedWindowLimiter_AllowN_Success(t *testing.T) {
	limiter, _, cleanup := setupFixedWindowTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: time.Minute,
		Prefix: "test",
	}

	
	result, err := limiter.AllowN(ctx, "user1", 5, config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)
	assert.Equal(t, 10, result.Remaining) 
}

func TestFixedWindowLimiter_AllowN_ExceedsLimit(t *testing.T) {
	limiter, _, cleanup := setupFixedWindowTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: time.Minute,
		Prefix: "test",
	}

	
	result, err := limiter.AllowN(ctx, "user1", 20, config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)
}

func TestFixedWindowLimiter_WindowReset(t *testing.T) {
	limiter, mr, cleanup := setupFixedWindowTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  2,
		Burst:  0,
		Window: time.Second,
		Prefix: "test",
	}

	
	for i := 0; i < 2; i++ {
		result, err := limiter.Allow(ctx, "user1", config)
		require.NoError(t, err)
		assert.True(t, result.Allowed)
	}

	
	result, err := limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)

	
	mr.FastForward(2 * time.Second)

	
	result, err = limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)
}

func TestFixedWindowLimiter_MultipleIdentifiers(t *testing.T) {
	limiter, _, cleanup := setupFixedWindowTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  1,
		Burst:  0,
		Window: time.Minute,
		Prefix: "test",
	}

	
	result, err := limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)

	result, err = limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)

	
	result, err = limiter.Allow(ctx, "user2", config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)
}

func TestFixedWindowLimiter_Reset(t *testing.T) {
	limiter, _, cleanup := setupFixedWindowTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  1,
		Burst:  0,
		Window: time.Minute,
		Prefix: "test",
	}

	
	result, err := limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)

	result, err = limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)

	
	err = limiter.Reset(ctx, "user1", config)
	require.NoError(t, err)

	
	result, err = limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)
}

func TestFixedWindowLimiter_DefaultPrefix(t *testing.T) {
	limiter, _, cleanup := setupFixedWindowTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: time.Minute,
		
	}

	result, err := limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)
}

func TestFixedWindowLimiter_ResetAtTime(t *testing.T) {
	limiter, _, cleanup := setupFixedWindowTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: time.Minute,
		Prefix: "test",
	}

	beforeAllow := time.Now()
	result, err := limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)

	
	assert.True(t, result.ResetAt.After(beforeAllow))
	assert.True(t, result.ResetAt.Before(beforeAllow.Add(2*time.Minute)))
	
	
	assert.True(t, result.RetryAfter > 0)
}

func TestFixedWindowLimiter_ConcurrentRequests(t *testing.T) {
	limiter, _, cleanup := setupFixedWindowTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  100,
		Burst:  0,
		Window: time.Minute,
		Prefix: "test",
	}

	
	done := make(chan bool, 100)
	for i := 0; i < 100; i++ {
		go func() {
			_, err := limiter.Allow(ctx, "user1", config)
			assert.NoError(t, err)
			done <- true
		}()
	}

	
	for i := 0; i < 100; i++ {
		<-done
	}

	
	result, err := limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)
}