package config

import (
	"context"
	"time"

	"rate-limiter-doitpay/app/api/middleware"
	ratelimiter "rate-limiter-doitpay/app/api/rate_limiter"
	server "rate-limiter-doitpay/app/api/route"
	"rate-limiter-doitpay/internal/handler"
	"rate-limiter-doitpay/internal/repository"
	"rate-limiter-doitpay/internal/usecase"
	"rate-limiter-doitpay/pkg/validator"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

type BootstrapConfig struct {
	App      *gin.Engine
	Log      *logrus.Logger
	Validate *validator.Validator
	Config   *viperConfig
	Redis    *redis.Client
}


type usecaseConfigProvider struct {
	uc     usecase.RateLimitConfigUsecase
	prefix string
}

func (p *usecaseConfigProvider) GetConfig(ctx context.Context, identifier string) (ratelimiter.Config, error) {
	cfg, err := p.uc.GetConfigForRateLimiter(ctx, identifier)
	if err != nil {
		return ratelimiter.Config{}, err
	}
	prefix := p.prefix
	if prefix == "" {
		prefix = "ratelimit"
	}
	return ratelimiter.Config{
		Limit:  cfg.MaxRequests,
		Burst:  cfg.Burst,
		Window: time.Duration(cfg.WindowSeconds) * time.Second,
		Prefix: prefix,
	}, nil
}

func Bootstrap(cfg *BootstrapConfig) {
	
	limiter := ratelimiter.NewRateLimiter(cfg.Config.ALGORITHM(), cfg.Redis)

	
	defaultRateLimitConfig := ratelimiter.LoadDefaultConfigFromEnv(
		cfg.Config.Viper,
	)

	
	ratelimiterCfgRepo := repository.NewRedisRateLimitConfigRepository(cfg.Redis)
	rateLimitConfigUsecase := usecase.NewRateLimitConfigUsecase(
		ratelimiterCfgRepo,
		cfg.Log,
		int(cfg.Config.REQUESTPERWINDOW()),
		cfg.Config.WINDOWSIZESECONDS(),
		int(cfg.Config.BURSTSIZE()),
	)

	
	configProvider := &usecaseConfigProvider{
		uc:     rateLimitConfigUsecase,
		prefix: defaultRateLimitConfig.Prefix,
	}

	
	rateLimitMiddleware := middleware.NewRateLimitMiddleware(
		limiter,
		configProvider,
		middleware.CombinedExtractor(
			middleware.ExtractByAPIKey,
			middleware.ExtractByUserID,
			middleware.ExtractByIP,
		),
		cfg.Log,
	)

	
	productRepository := repository.NewRedisItemRepository(cfg.Redis)
	productUsecase := usecase.NewProductUsecase(cfg.Validate, cfg.Log, productRepository)
	productHandler := handler.NewProductHandler(cfg.Log, productUsecase)

	
	rateLimitConfigHandler := handler.NewRateLimitConfigHandler(cfg.Log, rateLimitConfigUsecase)

	routeConfig := server.RouteConfig{
		ProductHandler:   productHandler,
		App:              cfg.App,
		RateLimiterMW:    rateLimitMiddleware,
		RateLimitConfig:  rateLimitConfigHandler,
	}
	routeConfig.RegisterRoutes()
}