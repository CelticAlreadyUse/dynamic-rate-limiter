package repository

import (
	"context"
	"rate-limiter-doitpay/internal/entity"
)


type RateLimitConfigRepository interface {
	
	Create(ctx context.Context, config entity.RateLimitConfig) error

	Update(ctx context.Context, config entity.RateLimitConfig) error
	
	Get(ctx context.Context, clientID string) (*entity.RateLimitConfig, error)
	
	GetAll(ctx context.Context) ([]entity.RateLimitConfig, error)
	
	Delete(ctx context.Context, clientID string) error
	
	Exists(ctx context.Context, clientID string) (bool, error)
}