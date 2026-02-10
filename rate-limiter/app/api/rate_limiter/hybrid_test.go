package ratelimiter

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupHybridTest(t *testing.T) (*HybridLimiter, *miniredis.Miniredis, func()) {
	mr := miniredis.RunT(t)
	
	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	limiter := NewHybridLimiter(client)

	cleanup := func() {
		client.Close()
		mr.Close()
	}

	return limiter, mr, cleanup
}

func TestHybridLimiter_Allow_Success(t *testing.T) {
	limiter, _, cleanup := setupHybridTest(t)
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
}

func TestHybridLimiter_AllowN_Success(t *testing.T) {
	limiter, _, cleanup := setupHybridTest(t)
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
}

func TestHybridLimiter_TokenBucketConstraint(t *testing.T) {
	limiter, _, cleanup := setupHybridTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: time.Second,
		Prefix: "test",
	}

	
	result, err := limiter.AllowN(ctx, "user1", 15, config)
	require.NoError(t, err)
	assert.True(t, result.Allowed)

	
	result, err = limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)
}

func TestHybridLimiter_FixedWindowConstraint(t *testing.T) {
	limiter, _, cleanup := setupHybridTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  3,
		Burst:  10, 
		Window: time.Second,
		Prefix: "test",
	}

	
	for i := 0; i < 3; i++ {
		result, err := limiter.Allow(ctx, "user1", config)
		require.NoError(t, err)
		assert.True(t, result.Allowed, "Request %d should be allowed", i+1)
	}

	
	result, err := limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed, "Should be denied by fixed window limit")
}

func TestHybridLimiter_EmptyIdentifier(t *testing.T) {
	limiter, _, cleanup := setupHybridTest(t)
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

func TestHybridLimiter_MultipleIdentifiers(t *testing.T) {
	limiter, _, cleanup := setupHybridTest(t)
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

func TestHybridLimiter_Reset(t *testing.T) {
	limiter, _, cleanup := setupHybridTest(t)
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

func TestHybridLimiter_DefaultPrefix(t *testing.T) {
	limiter, _, cleanup := setupHybridTest(t)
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

func TestHybridLimiter_TokenRefill(t *testing.T) {
	limiter, mr, cleanup := setupHybridTest(t)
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

	
	result, err = limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)

	
	mr.FastForward(500 * time.Millisecond)

	
	result, err = limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	
}

func TestHybridLimiter_WindowReset(t *testing.T) {
	limiter, mr, cleanup := setupHybridTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  3,
		Burst:  10,
		Window: time.Second,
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

	
	mr.FastForward(2 * time.Second)

	
	result, err = limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	
}

func TestHybridLimiter_BurstHandling(t *testing.T) {
	limiter, _, cleanup := setupHybridTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  5,
		Burst:  10, 
		Window: time.Second,
		Prefix: "test",
	}

	
	
	for i := 0; i < 5; i++ {
		result, err := limiter.Allow(ctx, "user1", config)
		require.NoError(t, err)
		assert.True(t, result.Allowed, "Request %d should be allowed", i+1)
	}

	
	result, err := limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)
}

func TestHybridLimiter_LargeAllowN(t *testing.T) {
	limiter, _, cleanup := setupHybridTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: time.Second,
		Prefix: "test",
	}

	
	result, err := limiter.AllowN(ctx, "user1", 20, config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)
}

func TestHybridLimiter_ResetAt(t *testing.T) {
	limiter, _, cleanup := setupHybridTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: time.Second,
		Prefix: "test",
	}

	beforeAllow := time.Now()
	result, err := limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)

	
	assert.True(t, result.ResetAt.After(beforeAllow))
	
	
	assert.True(t, result.RetryAfter >= 0)
}
func TestHybridLimiter_ConcurrentRequests_StrictLimit(t *testing.T) {
	limiter, _, cleanup := setupHybridTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  50,
		Burst:  50,
		Window: time.Second,
		Prefix: "test",
	}

	var allowedCount int64
	var deniedCount int64

	var wg sync.WaitGroup
	totalRequests := 100

	wg.Add(totalRequests)

	for i := 0; i < totalRequests; i++ {
		go func() {
			defer wg.Done()

			result, err := limiter.Allow(ctx, "user1", config)
			require.NoError(t, err)

			if result.Allowed {
				atomic.AddInt64(&allowedCount, 1)
			} else {
				atomic.AddInt64(&deniedCount, 1)
			}
		}()
	}

	wg.Wait()

	// Strict hybrid: max allowed per window = Limit
	assert.InDelta(t, int64(config.Limit), allowedCount, 5)

	// Sisanya harus ditolak
	assert.Equal(t, int64(totalRequests)-allowedCount, deniedCount)
}


func TestHybridLimiter_BothConstraintsActive(t *testing.T) {
	limiter, mr, cleanup := setupHybridTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  10,
		Burst:  5,
		Window: time.Second,
		Prefix: "test",
	}

	
	for i := 0; i < 10; i++ {
		result, err := limiter.Allow(ctx, "user1", config)
		require.NoError(t, err)
		assert.True(t, result.Allowed, "Request %d should be allowed", i+1)
	}

	
	result, err := limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed, "Should be denied by window limit")

	
	mr.FastForward(500 * time.Millisecond)
	
	result, err = limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	
}

func TestHybridLimiter_ZeroConfig(t *testing.T) {
	limiter, _, cleanup := setupHybridTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  0,
		Burst:  0,
		Window: time.Second,
		Prefix: "test",
	}

	
	result, err := limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)
}

func TestHybridLimiter_HighThroughput(t *testing.T) {
	limiter, _, cleanup := setupHybridTest(t)
	defer cleanup()

	ctx := context.Background()
	config := Config{
		Limit:  1000,
		Burst:  500,
		Window: time.Second,
		Prefix: "test",
	}

	
	allowedCount := 0
	for i := 0; i < 1000; i++ {
		result, err := limiter.Allow(ctx, "user1", config)
		require.NoError(t, err)
		if result.Allowed {
			allowedCount++
		}
	}

	
	assert.Equal(t, 1000, allowedCount)

	
	result, err := limiter.Allow(ctx, "user1", config)
	require.NoError(t, err)
	assert.False(t, result.Allowed)
}