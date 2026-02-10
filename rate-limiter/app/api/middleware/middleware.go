package middleware

import (
	"context"
	"net/http"
	ratelimiter "rate-limiter-doitpay/app/api/rate_limiter"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type IdentifierExtractor func(*gin.Context) string

type RateLimitMiddleware struct {
	limiter        ratelimiter.RateLimiter
	configProvider ratelimiter.ConfigProvider
	extractor      IdentifierExtractor
	logger         *logrus.Logger
}

func NewRateLimitMiddleware(
	limiter ratelimiter.RateLimiter,
	configProvider ratelimiter.ConfigProvider,
	extractor IdentifierExtractor,
	logger *logrus.Logger,
) *RateLimitMiddleware {

	return &RateLimitMiddleware{
		limiter:   limiter,
		configProvider: configProvider,
		extractor: extractor,
		logger:    logger,
	}
}
func (m *RateLimitMiddleware) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		identifier := m.extractor(c)
		if identifier == "" {
			identifier = c.ClientIP()
		}
		m.logger.WithFields(logrus.Fields{
		"identifier": identifier,
		"method":     c.Request.Method,
		"path":       c.Request.URL.Path,
		"clientIP":   c.ClientIP(),
	}).Info("incoming request")
		ctx, cancel := context.WithTimeout(c.Request.Context(), 250*time.Millisecond)
		defer cancel()

		config, err := m.configProvider.GetConfig(ctx, identifier)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid client configuration",
			})
			return
		}
		
		result, err := m.limiter.Allow(
			ctx,
			identifier,
			config,
		)
		if err != nil {
			m.logger.WithFields(logrus.Fields{
				"identifier": identifier,
				"error":      err.Error(),
			}).Error("rate limit check failed")

			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
			return
		}

		c.Header("X-RateLimit-Limit", strconv.Itoa(result.Limit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(result.Remaining))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(result.ResetAt.Unix(), 10))
		m.logger.WithFields(logrus.Fields{
			"identifier": identifier,
			"currentRequests": result.Remaining,
			"limit": result.Limit,
		}).Info("Rate limit check")
		if !result.Allowed {
			retryAfter := int(result.RetryAfter.Seconds())
			if retryAfter < 0 {
				retryAfter = 0
			}

			c.Header("Retry-After", strconv.Itoa(retryAfter))

			m.logger.WithFields(logrus.Fields{
				"identifier": identifier,
				"remaining":  result.Remaining,
			}).Warn("rate limit exceeded")

			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			return
		}
		c.Next()
	}
}


func ExtractByIP(c *gin.Context) string {
	return c.ClientIP()
}

func ExtractByAPIKey(c *gin.Context) string {
	if auth := c.GetHeader("Authorization"); auth != "" {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	
	if apiKey := c.GetHeader("X-API-Key"); apiKey != "" {
		return apiKey
	}
	return ExtractByIP(c)
}

func ExtractByUserID(c *gin.Context) string {
	if userID, exists := c.Get("userID"); exists {
		if userIDStr, ok := userID.(string); ok {
			return "user:" + userIDStr
		}
	}
	return ExtractByIP(c)
}

func CombinedExtractor(extractors ...IdentifierExtractor) IdentifierExtractor {
	return func(c *gin.Context) string {
		for _, extractor := range extractors {
			if id := extractor(c); id != "" {
				return id
			}
		}
		return ExtractByIP(c)
	}
}