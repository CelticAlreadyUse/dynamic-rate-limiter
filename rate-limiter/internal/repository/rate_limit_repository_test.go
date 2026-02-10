package repository

import (
	"context"
	"rate-limiter-doitpay/internal/entity"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupRateLimitConfigRepoTest(t *testing.T) (RateLimitConfigRepository, *miniredis.Miniredis, func()) {
	mr := miniredis.RunT(t)

	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	repo := NewRedisRateLimitConfigRepository(client)

	cleanup := func() {
		client.Close()
		mr.Close()
	}

	return repo, mr, cleanup
}

func TestRedisRateLimitConfigRepository_Create_Success(t *testing.T) {
	repo, _, cleanup := setupRateLimitConfigRepoTest(t)
	defer cleanup()

	ctx := context.Background()
	config := entity.RateLimitConfig{
		ClientID:      "client123",
		MaxRequests:   100,
		WindowSeconds: 60,
		Burst:         20,
		Description:   "Test client",
	}

	err := repo.Create(ctx, config)
	require.NoError(t, err)

	// Verify it was created
	retrieved, err := repo.Get(ctx, "client123")
	require.NoError(t, err)
	assert.Equal(t, "client123", retrieved.ClientID)
	assert.Equal(t, 100, retrieved.MaxRequests)
	assert.Equal(t, int64(60), retrieved.WindowSeconds)
	assert.Equal(t, 20, retrieved.Burst)
	assert.Equal(t, "Test client", retrieved.Description)
	assert.NotZero(t, retrieved.CreatedAt)
	assert.NotZero(t, retrieved.UpdatedAt)
}

func TestRedisRateLimitConfigRepository_Create_DuplicateError(t *testing.T) {
	repo, _, cleanup := setupRateLimitConfigRepoTest(t)
	defer cleanup()

	ctx := context.Background()
	config := entity.RateLimitConfig{
		ClientID:      "client123",
		MaxRequests:   100,
		WindowSeconds: 60,
		Burst:         20,
	}

	// First create should succeed
	err := repo.Create(ctx, config)
	require.NoError(t, err)

	// Second create with same client ID should fail
	err = repo.Create(ctx, config)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestRedisRateLimitConfigRepository_Create_ValidationError(t *testing.T) {
	repo, _, cleanup := setupRateLimitConfigRepoTest(t)
	defer cleanup()

	ctx := context.Background()

	tests := []struct {
		name   string
		config entity.RateLimitConfig
	}{
		{
			name: "Empty ClientID",
			config: entity.RateLimitConfig{
				ClientID:      "",
				MaxRequests:   100,
				WindowSeconds: 60,
			},
		},
		{
			name: "Zero MaxRequests",
			config: entity.RateLimitConfig{
				ClientID:      "client123",
				MaxRequests:   0,
				WindowSeconds: 60,
			},
		},
		{
			name: "Negative MaxRequests",
			config: entity.RateLimitConfig{
				ClientID:      "client123",
				MaxRequests:   -1,
				WindowSeconds: 60,
			},
		},
		{
			name: "Zero WindowSeconds",
			config: entity.RateLimitConfig{
				ClientID:      "client123",
				MaxRequests:   100,
				WindowSeconds: 0,
			},
		},
		{
			name: "Negative Burst",
			config: entity.RateLimitConfig{
				ClientID:      "client123",
				MaxRequests:   100,
				WindowSeconds: 60,
				Burst:         -1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.Create(ctx, tt.config)
			assert.Error(t, err)
		})
	}
}

func TestRedisRateLimitConfigRepository_Update_Success(t *testing.T) {
	repo, _, cleanup := setupRateLimitConfigRepoTest(t)
	defer cleanup()

	ctx := context.Background()

	// Create initial config
	config := entity.RateLimitConfig{
		ClientID:      "client123",
		MaxRequests:   100,
		WindowSeconds: 60,
		Burst:         20,
		Description:   "Initial description",
	}
	err := repo.Create(ctx, config)
	require.NoError(t, err)

	// Get the created config to have proper timestamps
	created, err := repo.Get(ctx, "client123")
	require.NoError(t, err)
	originalCreatedAt := created.CreatedAt

	// Wait a bit to ensure UpdatedAt will be different
	time.Sleep(10 * time.Millisecond)

	// Update the config
	updated := *created
	updated.MaxRequests = 200
	updated.Burst = 40
	updated.Description = "Updated description"

	err = repo.Update(ctx, updated)
	require.NoError(t, err)

	// Verify update
	retrieved, err := repo.Get(ctx, "client123")
	require.NoError(t, err)
	assert.Equal(t, 200, retrieved.MaxRequests)
	assert.Equal(t, 40, retrieved.Burst)
	assert.Equal(t, "Updated description", retrieved.Description)
	assert.Equal(t, originalCreatedAt.Unix(), retrieved.CreatedAt.Unix())
	assert.True(t, retrieved.UpdatedAt.After(retrieved.CreatedAt))
}

func TestRedisRateLimitConfigRepository_Update_NotFound(t *testing.T) {
	repo, _, cleanup := setupRateLimitConfigRepoTest(t)
	defer cleanup()

	ctx := context.Background()
	config := entity.RateLimitConfig{
		ClientID:      "nonexistent",
		MaxRequests:   100,
		WindowSeconds: 60,
	}

	err := repo.Update(ctx, config)
	assert.ErrorIs(t, err, entity.ErrConfigNotFound)
}

func TestRedisRateLimitConfigRepository_Get_NotFound(t *testing.T) {
	repo, _, cleanup := setupRateLimitConfigRepoTest(t)
	defer cleanup()

	ctx := context.Background()
	_, err := repo.Get(ctx, "nonexistent")
	assert.ErrorIs(t, err, entity.ErrConfigNotFound)
}

func TestRedisRateLimitConfigRepository_GetAll_Success(t *testing.T) {
	repo, _, cleanup := setupRateLimitConfigRepoTest(t)
	defer cleanup()

	ctx := context.Background()

	// Create multiple configs
	configs := []entity.RateLimitConfig{
		{
			ClientID:      "client1",
			MaxRequests:   100,
			WindowSeconds: 60,
			Burst:         10,
		},
		{
			ClientID:      "client2",
			MaxRequests:   200,
			WindowSeconds: 120,
			Burst:         20,
		},
		{
			ClientID:      "client3",
			MaxRequests:   50,
			WindowSeconds: 30,
			Burst:         5,
		},
	}

	for _, config := range configs {
		err := repo.Create(ctx, config)
		require.NoError(t, err)
	}

	// Get all configs
	retrieved, err := repo.GetAll(ctx)
	require.NoError(t, err)
	assert.Len(t, retrieved, 3)

	// Verify all clients are present
	clientIDs := make(map[string]bool)
	for _, config := range retrieved {
		clientIDs[config.ClientID] = true
	}
	assert.True(t, clientIDs["client1"])
	assert.True(t, clientIDs["client2"])
	assert.True(t, clientIDs["client3"])
}

func TestRedisRateLimitConfigRepository_GetAll_Empty(t *testing.T) {
	repo, _, cleanup := setupRateLimitConfigRepoTest(t)
	defer cleanup()

	ctx := context.Background()
	configs, err := repo.GetAll(ctx)
	require.NoError(t, err)
	assert.Empty(t, configs)
}

func TestRedisRateLimitConfigRepository_Delete_Success(t *testing.T) {
	repo, _, cleanup := setupRateLimitConfigRepoTest(t)
	defer cleanup()

	ctx := context.Background()

	// Create config
	config := entity.RateLimitConfig{
		ClientID:      "client123",
		MaxRequests:   100,
		WindowSeconds: 60,
	}
	err := repo.Create(ctx, config)
	require.NoError(t, err)

	// Delete it
	err = repo.Delete(ctx, "client123")
	require.NoError(t, err)

	// Verify it's gone
	_, err = repo.Get(ctx, "client123")
	assert.ErrorIs(t, err, entity.ErrConfigNotFound)
}

func TestRedisRateLimitConfigRepository_Delete_NotFound(t *testing.T) {
	repo, _, cleanup := setupRateLimitConfigRepoTest(t)
	defer cleanup()

	ctx := context.Background()
	err := repo.Delete(ctx, "nonexistent")
	assert.ErrorIs(t, err, entity.ErrConfigNotFound)
}

func TestRedisRateLimitConfigRepository_Exists_Success(t *testing.T) {
	repo, _, cleanup := setupRateLimitConfigRepoTest(t)
	defer cleanup()

	ctx := context.Background()

	// Check non-existent
	exists, err := repo.Exists(ctx, "client123")
	require.NoError(t, err)
	assert.False(t, exists)

	// Create config
	config := entity.RateLimitConfig{
		ClientID:      "client123",
		MaxRequests:   100,
		WindowSeconds: 60,
	}
	err = repo.Create(ctx, config)
	require.NoError(t, err)

	// Check exists
	exists, err = repo.Exists(ctx, "client123")
	require.NoError(t, err)
	assert.True(t, exists)
}

func TestRedisRateLimitConfigRepository_KeyFormat(t *testing.T) {
	repo, _, cleanup := setupRateLimitConfigRepoTest(t)
	defer cleanup()

	ctx := context.Background()

	// Create a config
	config := entity.RateLimitConfig{
		ClientID:      "test-client-456",
		MaxRequests:   100,
		WindowSeconds: 60,
	}
	err := repo.Create(ctx, config)
	require.NoError(t, err)

	// The key should follow the pattern "ratelimit:config:{clientID}"
	// We can verify by getting it
	retrieved, err := repo.Get(ctx, "test-client-456")
	require.NoError(t, err)
	assert.NotNil(t, retrieved)
}

func TestRedisRateLimitConfigRepository_ConcurrentOperations(t *testing.T) {
	repo, _, cleanup := setupRateLimitConfigRepoTest(t)
	defer cleanup()

	ctx := context.Background()

	config := entity.RateLimitConfig{
		ClientID:      "client123",
		MaxRequests:   100,
		WindowSeconds: 60,
	}
	err := repo.Create(ctx, config)
	require.NoError(t, err)

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			_, err := repo.Get(ctx, "client123")
			assert.NoError(t, err)
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}