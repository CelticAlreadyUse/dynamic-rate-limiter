package usecase

import (
	"context"
	"rate-limiter-doitpay/internal/entity"
	"rate-limiter-doitpay/internal/model"
)


type RateLimitConfigUsecase interface {
	
	CreateConfig(ctx context.Context, req model.CreateRateLimitConfigRequest) (*model.RateLimitConfigResponse, error)

	
	UpdateConfig(ctx context.Context, clientID string, req model.UpdateRateLimitConfigRequest) (*model.RateLimitConfigResponse, error)

	
	GetConfig(ctx context.Context, clientID string) (*model.RateLimitConfigResponse, error)

	
	GetAllConfigs(ctx context.Context) ([]model.RateLimitConfigResponse, error)

	
	DeleteConfig(ctx context.Context, clientID string) error

	
	GetConfigForRateLimiter(ctx context.Context, clientID string) (entity.RateLimitConfig, error)
}