package usecase

import (
	"context"
	"fmt"
	"rate-limiter-doitpay/internal/entity"
	"rate-limiter-doitpay/internal/model"
	"rate-limiter-doitpay/internal/repository"

	"github.com/sirupsen/logrus"
)

type rateLimitConfigUsecase struct {
	repo           repository.RateLimitConfigRepository
	logger         *logrus.Logger
	defaultConfig  entity.RateLimitConfig
}


func NewRateLimitConfigUsecase(
	repo repository.RateLimitConfigRepository,
	logger *logrus.Logger,
	defaultMaxRequests int,
	defaultWindowSeconds int64,
	defaultBurst int,
) RateLimitConfigUsecase {
	return &rateLimitConfigUsecase{
		repo:   repo,
		logger: logger,
		defaultConfig: entity.RateLimitConfig{
			MaxRequests:   defaultMaxRequests,
			WindowSeconds: defaultWindowSeconds,
			Burst:         defaultBurst,
		},
	}
}

func (u *rateLimitConfigUsecase) CreateConfig(ctx context.Context, req model.CreateRateLimitConfigRequest) (*model.RateLimitConfigResponse, error) {
	u.logger.WithFields(logrus.Fields{
		"client_id":      req.ClientID,
		"max_requests":   req.MaxRequests,
		"window_seconds": req.WindowSeconds,
	}).Info("Creating rate limit config")

	config := entity.RateLimitConfig{
		ClientID:      req.ClientID,
		MaxRequests:   req.MaxRequests,
		WindowSeconds: req.WindowSeconds,
		Burst:         req.Burst,
		Description:   req.Description,
	}

	if err := u.repo.Create(ctx, config); err != nil {
		u.logger.WithError(err).Error("Failed to create rate limit config")
		return nil, fmt.Errorf("failed to create config: %w", err)
	}

	
	created, err := u.repo.Get(ctx, req.ClientID)
	if err != nil {
		u.logger.WithError(err).Error("Failed to retrieve created config")
		return nil, fmt.Errorf("failed to retrieve created config: %w", err)
	}

	return u.toResponse(created), nil
}

func (u *rateLimitConfigUsecase) UpdateConfig(ctx context.Context, clientID string, req model.UpdateRateLimitConfigRequest) (*model.RateLimitConfigResponse, error) {
	u.logger.WithFields(logrus.Fields{
		"client_id": clientID,
	}).Info("Updating rate limit config")

	
	existing, err := u.repo.Get(ctx, clientID)
	if err != nil {
		u.logger.WithError(err).Error("Failed to get existing config")
		return nil, fmt.Errorf("failed to get existing config: %w", err)
	}

	
	if req.MaxRequests != nil {
		existing.MaxRequests = *req.MaxRequests
	}
	if req.WindowSeconds != nil {
		existing.WindowSeconds = *req.WindowSeconds
	}
	if req.Burst != nil {
		existing.Burst = *req.Burst
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}

	
	if err := u.repo.Update(ctx, *existing); err != nil {
		u.logger.WithError(err).Error("Failed to update rate limit config")
		return nil, fmt.Errorf("failed to update config: %w", err)
	}

	
	updated, err := u.repo.Get(ctx, clientID)
	if err != nil {
		u.logger.WithError(err).Error("Failed to retrieve updated config")
		return nil, fmt.Errorf("failed to retrieve updated config: %w", err)
	}

	return u.toResponse(updated), nil
}

func (u *rateLimitConfigUsecase) GetConfig(ctx context.Context, clientID string) (*model.RateLimitConfigResponse, error) {
	u.logger.WithField("client_id", clientID).Info("Getting rate limit config")

	config, err := u.repo.Get(ctx, clientID)
	if err != nil {
		u.logger.WithError(err).Error("Failed to get rate limit config")
		return nil, fmt.Errorf("failed to get config: %w", err)
	}

	return u.toResponse(config), nil
}

func (u *rateLimitConfigUsecase) GetAllConfigs(ctx context.Context) ([]model.RateLimitConfigResponse, error) {
	u.logger.Info("Getting all rate limit configs")

	configs, err := u.repo.GetAll(ctx)
	if err != nil {
		u.logger.WithError(err).Error("Failed to get all configs")
		return nil, fmt.Errorf("failed to get all configs: %w", err)
	}

	responses := make([]model.RateLimitConfigResponse, 0, len(configs))
	for _, config := range configs {
		responses = append(responses, *u.toResponse(&config))
	}

	return responses, nil
}

func (u *rateLimitConfigUsecase) DeleteConfig(ctx context.Context, clientID string) error {
	u.logger.WithField("client_id", clientID).Info("Deleting rate limit config")

	if err := u.repo.Delete(ctx, clientID); err != nil {
		u.logger.WithError(err).Error("Failed to delete rate limit config")
		return fmt.Errorf("failed to delete config: %w", err)
	}

	return nil
}

func (u *rateLimitConfigUsecase) GetConfigForRateLimiter(ctx context.Context, clientID string) (entity.RateLimitConfig, error) {
	config, err := u.repo.Get(ctx, clientID)
	if err != nil {
		
		if err == entity.ErrConfigNotFound {
			u.logger.WithField("client_id", clientID).Debug("Config not found, using defaults")
			defaultCopy := u.defaultConfig
			defaultCopy.ClientID = clientID
			return defaultCopy, nil
		}
		return entity.RateLimitConfig{}, err
	}

	return *config, nil
}

func (u *rateLimitConfigUsecase) toResponse(config *entity.RateLimitConfig) *model.RateLimitConfigResponse {
	return &model.RateLimitConfigResponse{
		ClientID:      config.ClientID,
		MaxRequests:   config.MaxRequests,
		WindowSeconds: config.WindowSeconds,
		Burst:         config.Burst,
		Description:   config.Description,
		CreatedAt:     config.CreatedAt,
		UpdatedAt:     config.UpdatedAt,
	}
}