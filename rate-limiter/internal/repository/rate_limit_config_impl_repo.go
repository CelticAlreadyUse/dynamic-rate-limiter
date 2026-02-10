package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"rate-limiter-doitpay/internal/entity"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisRateLimitConfigRepository struct {
	client *redis.Client
}

func NewRedisRateLimitConfigRepository(client *redis.Client) RateLimitConfigRepository {
	return &RedisRateLimitConfigRepository{
		client: client,
	}
}

func (r *RedisRateLimitConfigRepository) key(clientID string) string {
	return fmt.Sprintf("ratelimit:config:%s", clientID)
}

func (r *RedisRateLimitConfigRepository) Create(ctx context.Context, config entity.RateLimitConfig) error {
	
	exists, err := r.Exists(ctx, config.ClientID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("configuration already exists for client: %s", config.ClientID)
	}

	
	now := time.Now()
	config.CreatedAt = now
	config.UpdatedAt = now

	
	if err := config.Validate(); err != nil {
		return err
	}

	
	data, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	
	return r.client.Set(ctx, r.key(config.ClientID), data, 0).Err()
}

func (r *RedisRateLimitConfigRepository) Update(ctx context.Context, config entity.RateLimitConfig) error {
	
	exists, err := r.Exists(ctx, config.ClientID)
	if err != nil {
		return err
	}
	if !exists {
		return entity.ErrConfigNotFound
	}

	
	existing, err := r.Get(ctx, config.ClientID)
	if err != nil {
		return err
	}

	
	config.CreatedAt = existing.CreatedAt
	config.UpdatedAt = time.Now()

	
	if err := config.Validate(); err != nil {
		return err
	}

	
	data, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	
	return r.client.Set(ctx, r.key(config.ClientID), data, 0).Err()
}

func (r *RedisRateLimitConfigRepository) Get(ctx context.Context, clientID string) (*entity.RateLimitConfig, error) {
	val, err := r.client.Get(ctx, r.key(clientID)).Result()
	if err == redis.Nil {
		return nil, entity.ErrConfigNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get config: %w", err)
	}

	var config entity.RateLimitConfig
	if err := json.Unmarshal([]byte(val), &config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &config, nil
}

func (r *RedisRateLimitConfigRepository) GetAll(ctx context.Context) ([]entity.RateLimitConfig, error) {
	var configs []entity.RateLimitConfig

	var cursor uint64
	pattern := "ratelimit:config:*"

	for {
		keys, nextCursor, err := r.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return nil, fmt.Errorf("failed to scan keys: %w", err)
		}

		for _, key := range keys {
			val, err := r.client.Get(ctx, key).Result()
			if err != nil {
				continue
			}

			var config entity.RateLimitConfig
			if err := json.Unmarshal([]byte(val), &config); err != nil {
				continue
			}

			configs = append(configs, config)
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	return configs, nil
}

func (r *RedisRateLimitConfigRepository) Delete(ctx context.Context, clientID string) error {
	result, err := r.client.Del(ctx, r.key(clientID)).Result()
	if err != nil {
		return fmt.Errorf("failed to delete config: %w", err)
	}
	if result == 0 {
		return entity.ErrConfigNotFound
	}
	return nil
}

func (r *RedisRateLimitConfigRepository) Exists(ctx context.Context, clientID string) (bool, error) {
	result, err := r.client.Exists(ctx, r.key(clientID)).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check existence: %w", err)
	}
	return result > 0, nil
}