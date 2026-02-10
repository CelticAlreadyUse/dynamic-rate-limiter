package repository

import (
	"context"
	"encoding/json"
	"rate-limiter-doitpay/internal/entity"

	"github.com/redis/go-redis/v9"
)

type RedisItemRepository struct {
	client *redis.Client
}
func NewRedisItemRepository(redis *redis.Client)ItemRepository{
	return &RedisItemRepository{
		client: redis,
	}
}
func (r *RedisItemRepository) key(id string) string {
	return "item:" + id
}

func (r *RedisItemRepository) Create(ctx context.Context, item entity.Item) error {
    data, _ := json.Marshal(item)
    return r.client.Set(ctx, r.key(item.ID), data, 0).Err()
}
func (r *RedisItemRepository) Update(ctx context.Context, item entity.Item) error {
    exists, err := r.client.Exists(ctx, r.key(item.ID)).Result()
    if err != nil {
        return err
    }
    if exists == 0 {
        return redis.Nil 
    }

    data, err := json.Marshal(item)
    if err != nil {
        return err
    }

    return r.client.Set(ctx, r.key(item.ID), data, 0).Err()
}
func (r *RedisItemRepository) Get(ctx context.Context, id string) (*entity.Item, error) {
    val, err := r.client.Get(ctx, r.key(id)).Result()
    if err == redis.Nil {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }

    var item entity.Item
    json.Unmarshal([]byte(val), &item)
    return &item, nil
}
func (r *RedisItemRepository) GetAll(ctx context.Context) ([]entity.Item, error) {
	var items []entity.Item

	var cursor uint64
	for {
		keys, nextCursor, err := r.client.Scan(ctx, cursor, "item:*", 10).Result()
		if err != nil {
			return nil, err
		}

		for _, key := range keys {
			val, err := r.client.Get(ctx, key).Result()
			if err != nil {
				continue
			}

			var item entity.Item
			err = json.Unmarshal([]byte(val), &item)
			if err != nil {
				continue
			}

			items = append(items, item)
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	return items, nil
}
func (r *RedisItemRepository) Delete(ctx context.Context, id string) error {
    return r.client.Del(ctx, r.key(id)).Err()
}
