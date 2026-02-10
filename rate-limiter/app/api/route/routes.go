package server

import (
	"rate-limiter-doitpay/app/api/middleware"
	"rate-limiter-doitpay/internal/handler"

	"github.com/gin-gonic/gin"
)

type RouteConfig struct {
	App *gin.Engine
	ProductHandler *handler.ProductHandler
	RateLimiterMW   *middleware.RateLimitMiddleware
	RateLimitConfig *handler.RateLimitConfigHandler
}

func (c *RouteConfig) RegisterRoutes() {
	router := c.App.Group("/api/v1")
	router.Use(c.RateLimiterMW.Middleware())
	router.Use(gin.Recovery())

	// Product
	router.POST("/product",c.ProductHandler.Create)
	router.GET("/product/:id",c.ProductHandler.Get)
	router.PUT("/product/:id",c.ProductHandler.Update)
	router.DELETE("/product/:id",c.ProductHandler.Delete)
	router.GET("/product",c.ProductHandler.List)

	// Rate limit Config
	router.POST("/config",c.RateLimitConfig.CreateConfig)
	router.PUT("/config/:client_id",c.RateLimitConfig.UpdateConfig)
	router.GET("/config/:client_id",c.RateLimitConfig.GetConfig)
	router.GET("/config",c.RateLimitConfig.GetAllConfigs)
	router.DELETE("/config/:client_id",c.RateLimitConfig.DeleteConfig)
}