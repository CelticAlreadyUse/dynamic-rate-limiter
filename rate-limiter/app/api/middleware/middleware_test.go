package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	ratelimiter "rate-limiter-doitpay/app/api/rate_limiter"
	"testing"
	"time"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockRateLimiter struct {
	mock.Mock
}

func (m *MockRateLimiter) Allow(ctx context.Context, identifier string, config ratelimiter.Config) (ratelimiter.Result, error) {
	args := m.Called(ctx, identifier, config)
	return args.Get(0).(ratelimiter.Result), args.Error(1)
}

func (m *MockRateLimiter) AllowN(ctx context.Context, identifier string, n int, config ratelimiter.Config) (ratelimiter.Result, error) {
	args := m.Called(ctx, identifier, n, config)
	return args.Get(0).(ratelimiter.Result), args.Error(1)
}

func (m *MockRateLimiter) Reset(ctx context.Context, identifier string, config ratelimiter.Config) error {
	args := m.Called(ctx, identifier, config)
	return args.Error(0)
}

type MockConfigProvider struct {
	mock.Mock
}

func (m *MockConfigProvider) GetConfig(ctx context.Context, identifier string) (ratelimiter.Config, error) {
	args := m.Called(ctx, identifier)
	return args.Get(0).(ratelimiter.Config), args.Error(1)
}


func setupTest() (*gin.Engine, *MockRateLimiter, *MockConfigProvider, *logrus.Logger) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	limiter := new(MockRateLimiter)
	configProvider := new(MockConfigProvider)
	logger := logrus.New()
	logger.SetOutput(logrus.StandardLogger().Out)
	
	return router, limiter, configProvider, logger
}

func createTestMiddleware(limiter *MockRateLimiter, configProvider *MockConfigProvider, extractor IdentifierExtractor, logger *logrus.Logger) *RateLimitMiddleware {
	return NewRateLimitMiddleware(limiter, configProvider, extractor, logger)
}

func TestRateLimitMiddleware_RequestAllowed(t *testing.T) {
	router, limiter, configProvider, logger := setupTest()
	
	middleware := createTestMiddleware(limiter, configProvider, ExtractByIP, logger)
	router.Use(middleware.Middleware())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	config := ratelimiter.Config{
		Limit:  10,
		Burst:  5,
		Window: time.Minute,
	}

	result := ratelimiter.Result{
		Allowed:    true,
		Limit:      15,
		Remaining:  14,
		ResetAt:    time.Now().Add(time.Minute),
		RetryAfter: 0,
	}

	configProvider.On("GetConfig", mock.Anything, mock.Anything).Return(config, nil)
	limiter.On("Allow", mock.Anything, mock.Anything, config).Return(result, nil)

	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "15", w.Header().Get("X-RateLimit-Limit"))
	assert.Equal(t, "14", w.Header().Get("X-RateLimit-Remaining"))
	assert.NotEmpty(t, w.Header().Get("X-RateLimit-Reset"))
	
	configProvider.AssertExpectations(t)
	limiter.AssertExpectations(t)
}

func TestRateLimitMiddleware_RequestDenied(t *testing.T) {
	router, limiter, configProvider, logger := setupTest()
	
	middleware := createTestMiddleware(limiter, configProvider, ExtractByIP, logger)
	router.Use(middleware.Middleware())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	config := ratelimiter.Config{
		Limit:  10,
		Burst:  5,
		Window: time.Minute,
	}

	result := ratelimiter.Result{
		Allowed:    false,
		Limit:      15,
		Remaining:  0,
		ResetAt:    time.Now().Add(time.Minute),
		RetryAfter: 30 * time.Second,
	}

	configProvider.On("GetConfig", mock.Anything, mock.Anything).Return(config, nil)
	limiter.On("Allow", mock.Anything, mock.Anything, config).Return(result, nil)

	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusTooManyRequests, w.Code)
	assert.Equal(t, "15", w.Header().Get("X-RateLimit-Limit"))
	assert.Equal(t, "0", w.Header().Get("X-RateLimit-Remaining"))
	assert.Equal(t, "30", w.Header().Get("Retry-After"))
	assert.Contains(t, w.Body.String(), "rate limit exceeded")
	
	configProvider.AssertExpectations(t)
	limiter.AssertExpectations(t)
}

func TestRateLimitMiddleware_ConfigProviderError(t *testing.T) {
	router, limiter, configProvider, logger := setupTest()
	
	middleware := createTestMiddleware(limiter, configProvider, ExtractByIP, logger)
	router.Use(middleware.Middleware())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	configProvider.On("GetConfig", mock.Anything, mock.Anything).Return(ratelimiter.Config{}, errors.New("config not found"))

	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), "invalid client configuration")
	
	configProvider.AssertExpectations(t)
	limiter.AssertNotCalled(t, "Allow")
}

func TestRateLimitMiddleware_LimiterError(t *testing.T) {
	router, limiter, configProvider, logger := setupTest()
	
	middleware := createTestMiddleware(limiter, configProvider, ExtractByIP, logger)
	router.Use(middleware.Middleware())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	config := ratelimiter.Config{
		Limit:  10,
		Burst:  5,
		Window: time.Minute,
	}

	configProvider.On("GetConfig", mock.Anything, mock.Anything).Return(config, nil)
	limiter.On("Allow", mock.Anything, mock.Anything, config).Return(ratelimiter.Result{}, errors.New("redis connection failed"))

	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "internal server error")
	
	configProvider.AssertExpectations(t)
	limiter.AssertExpectations(t)
}

func TestRateLimitMiddleware_EmptyIdentifierFallsBackToIP(t *testing.T) {
	router, limiter, configProvider, logger := setupTest()
	
	
	emptyExtractor := func(c *gin.Context) string {
		return ""
	}
	
	middleware := createTestMiddleware(limiter, configProvider, emptyExtractor, logger)
	router.Use(middleware.Middleware())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	config := ratelimiter.Config{
		Limit:  10,
		Burst:  5,
		Window: time.Minute,
	}

	result := ratelimiter.Result{
		Allowed:    true,
		Limit:      15,
		Remaining:  14,
		ResetAt:    time.Now().Add(time.Minute),
		RetryAfter: 0,
	}

	configProvider.On("GetConfig", mock.Anything, mock.Anything).Return(config, nil)
	limiter.On("Allow", mock.Anything, mock.Anything, config).Return(result, nil)

	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	
	limiter.AssertCalled(t, "Allow", mock.Anything, mock.Anything, config)
}

func TestRateLimitMiddleware_NegativeRetryAfter(t *testing.T) {
	router, limiter, configProvider, logger := setupTest()
	
	middleware := createTestMiddleware(limiter, configProvider, ExtractByIP, logger)
	router.Use(middleware.Middleware())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	config := ratelimiter.Config{
		Limit:  10,
		Burst:  5,
		Window: time.Minute,
	}

	result := ratelimiter.Result{
		Allowed:    false,
		Limit:      15,
		Remaining:  0,
		ResetAt:    time.Now().Add(-time.Minute), 
		RetryAfter: -30 * time.Second,            
	}

	configProvider.On("GetConfig", mock.Anything, mock.Anything).Return(config, nil)
	limiter.On("Allow", mock.Anything, mock.Anything, config).Return(result, nil)

	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusTooManyRequests, w.Code)
	assert.Equal(t, "0", w.Header().Get("Retry-After")) 
}

func TestRateLimitMiddleware_ContextTimeout(t *testing.T) {
	router, limiter, configProvider, logger := setupTest()
	
	middleware := createTestMiddleware(limiter, configProvider, ExtractByIP, logger)
	router.Use(middleware.Middleware())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	config := ratelimiter.Config{
		Limit:  10,
		Burst:  5,
		Window: time.Minute,
	}

	
	configProvider.On("GetConfig", mock.Anything, mock.Anything).Return(config, nil)
	limiter.On("Allow", mock.Anything, mock.Anything, config).Return(
		ratelimiter.Result{}, 
		context.DeadlineExceeded,
	)

	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestRateLimitMiddleware_MultipleRequests(t *testing.T) {
	router, limiter, configProvider, logger := setupTest()
	
	middleware := createTestMiddleware(limiter, configProvider, ExtractByIP, logger)
	router.Use(middleware.Middleware())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	config := ratelimiter.Config{
		Limit:  3,
		Burst:  0,
		Window: time.Minute,
	}

	configProvider.On("GetConfig", mock.Anything, mock.Anything).Return(config, nil)

	
	for i := 3; i > 0; i-- {
		result := ratelimiter.Result{
			Allowed:    true,
			Limit:      3,
			Remaining:  i - 1,
			ResetAt:    time.Now().Add(time.Minute),
			RetryAfter: 0,
		}
		limiter.On("Allow", mock.Anything, mock.Anything, config).Return(result, nil).Once()
	}

	
	deniedResult := ratelimiter.Result{
		Allowed:    false,
		Limit:      3,
		Remaining:  0,
		ResetAt:    time.Now().Add(time.Minute),
		RetryAfter: 30 * time.Second,
	}
	limiter.On("Allow", mock.Anything, mock.Anything, config).Return(deniedResult, nil).Once()

	
	for i := 0; i < 4; i++ {
		req, _ := http.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if i < 3 {
			assert.Equal(t, http.StatusOK, w.Code, "Request %d should succeed", i+1)
		} else {
			assert.Equal(t, http.StatusTooManyRequests, w.Code, "Request %d should be denied", i+1)
		}
	}
}

func TestExtractByIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	tests := []struct {
		name           string
		remoteAddr     string
		xForwardedFor  string
		xRealIP        string
		expectedIP     string
	}{
		{
			name:       "Direct IP",
			remoteAddr: "192.168.1.1:12345",
			expectedIP: "192.168.1.1",
		},
		{
			name:          "X-Forwarded-For header",
			remoteAddr:    "10.0.0.1:12345",
			xForwardedFor: "203.0.113.1, 198.51.100.1",
			expectedIP:    "203.0.113.1",
		},
		{
			name:       "X-Real-IP header",
			remoteAddr: "10.0.0.1:12345",
			xRealIP:    "203.0.113.5",
			expectedIP: "203.0.113.5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			
			req, _ := http.NewRequest(http.MethodGet, "/test", nil)
			req.RemoteAddr = tt.remoteAddr
			
			if tt.xForwardedFor != "" {
				req.Header.Set("X-Forwarded-For", tt.xForwardedFor)
			}
			if tt.xRealIP != "" {
				req.Header.Set("X-Real-IP", tt.xRealIP)
			}
			
			c.Request = req
			
			result := ExtractByIP(c)
			assert.Equal(t, tt.expectedIP, result)
		})
	}
}

func TestExtractByAPIKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	tests := []struct {
		name           string
		authorization  string
		apiKeyHeader   string
		remoteAddr     string
		expectedResult string
	}{
		{
			name:           "Bearer token",
			authorization:  "Bearer abc123xyz",
			expectedResult: "abc123xyz",
		},
		{
			name:           "X-API-Key header",
			apiKeyHeader:   "key-456-def",
			expectedResult: "key-456-def",
		},
		{
			name:           "Fallback to IP",
			remoteAddr:     "192.168.1.1:12345",
			expectedResult: "192.168.1.1",
		},
		{
			name:           "Bearer takes precedence over X-API-Key",
			authorization:  "Bearer token123",
			apiKeyHeader:   "key456",
			expectedResult: "token123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			
			req, _ := http.NewRequest(http.MethodGet, "/test", nil)
			req.RemoteAddr = tt.remoteAddr
			
			if tt.authorization != "" {
				req.Header.Set("Authorization", tt.authorization)
			}
			if tt.apiKeyHeader != "" {
				req.Header.Set("X-API-Key", tt.apiKeyHeader)
			}
			
			c.Request = req
			
			result := ExtractByAPIKey(c)
			assert.Equal(t, tt.expectedResult, result)
		})
	}
}

func TestExtractByUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	tests := []struct {
		name           string
		userID         interface{}
		setUserID      bool
		remoteAddr     string
		expectedResult string
	}{
		{
			name:           "Valid user ID",
			userID:         "user123",
			setUserID:      true,
			expectedResult: "user:user123",
		},
		{
			name:           "Non-string user ID",
			userID:         12345,
			setUserID:      true,
			remoteAddr:     "192.168.1.1:12345",
			expectedResult: "192.168.1.1",
		},
		{
			name:           "No user ID set",
			setUserID:      false,
			remoteAddr:     "192.168.1.1:12345",
			expectedResult: "192.168.1.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			
			req, _ := http.NewRequest(http.MethodGet, "/test", nil)
			req.RemoteAddr = tt.remoteAddr
			c.Request = req
			
			if tt.setUserID {
				c.Set("userID", tt.userID)
			}
			
			result := ExtractByUserID(c)
			assert.Equal(t, tt.expectedResult, result)
		})
	}
}

func TestCombinedExtractor(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	tests := []struct {
		name           string
		setupContext   func(*gin.Context)
		extractors     []IdentifierExtractor
		expectedResult string
	}{
		{
			name: "First extractor returns value",
			setupContext: func(c *gin.Context) {
				c.Set("userID", "user123")
			},
			extractors: []IdentifierExtractor{
				ExtractByUserID,
				ExtractByAPIKey,
				ExtractByIP,
			},
			expectedResult: "user:user123",
		},
		{
			name: "Second extractor returns value",
			setupContext: func(c *gin.Context) {
				c.Request.Header.Set("X-API-Key", "key456")
			},
			extractors: []IdentifierExtractor{
				ExtractByUserID, 
				ExtractByAPIKey,
			},
			expectedResult: "key456",
		},
		{
			name: "All extractors fail, fallback to IP",
			setupContext: func(c *gin.Context) {
				c.Request.RemoteAddr = "10.0.0.1:12345"
			},
			extractors: []IdentifierExtractor{
				func(c *gin.Context) string { return "" },
				func(c *gin.Context) string { return "" },
			},
			expectedResult: "10.0.0.1",
		},
		{
			name: "Empty extractors list",
			setupContext: func(c *gin.Context) {
				c.Request.RemoteAddr = "192.168.1.1:12345"
			},
			extractors:     []IdentifierExtractor{},
			expectedResult: "192.168.1.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			
			req, _ := http.NewRequest(http.MethodGet, "/test", nil)
			c.Request = req
			
			tt.setupContext(c)
			
			extractor := CombinedExtractor(tt.extractors...)
			result := extractor(c)
			assert.Equal(t, tt.expectedResult, result)
		})
	}
}

func TestNewRateLimitMiddleware(t *testing.T) {
	limiter := new(MockRateLimiter)
	configProvider := new(MockConfigProvider)
	logger := logrus.New()
	extractor := ExtractByIP

	middleware := NewRateLimitMiddleware(limiter, configProvider, extractor, logger)

	require.NotNil(t, middleware)
	assert.Equal(t, limiter, middleware.limiter)
	assert.Equal(t, configProvider, middleware.configProvider)
	assert.NotNil(t, middleware.extractor)
	assert.Equal(t, logger, middleware.logger)
}


func TestRateLimitMiddleware_DifferentHTTPMethods(t *testing.T) {
	router, limiter, configProvider, logger := setupTest()
	
	middleware := createTestMiddleware(limiter, configProvider, ExtractByIP, logger)
	router.Use(middleware.Middleware())
	
	router.GET("/test", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"method": "GET"}) })
	router.POST("/test", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"method": "POST"}) })
	router.PUT("/test", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"method": "PUT"}) })
	router.DELETE("/test", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"method": "DELETE"}) })

	config := ratelimiter.Config{
		Limit:  10,
		Burst:  5,
		Window: time.Minute,
	}

	result := ratelimiter.Result{
		Allowed:    true,
		Limit:      15,
		Remaining:  14,
		ResetAt:    time.Now().Add(time.Minute),
		RetryAfter: 0,
	}

	configProvider.On("GetConfig", mock.Anything, mock.Anything).Return(config, nil)
	limiter.On("Allow", mock.Anything, mock.Anything, config).Return(result, nil)

	methods := []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete}
	
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			req, _ := http.NewRequest(method, "/test", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code)
		})
	}
}

func TestRateLimitMiddleware_DifferentPaths(t *testing.T) {
	router, limiter, configProvider, logger := setupTest()
	
	middleware := createTestMiddleware(limiter, configProvider, ExtractByIP, logger)
	router.Use(middleware.Middleware())
	
	router.GET("/api/v1/users", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"path": "users"}) })
	router.GET("/api/v1/posts", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"path": "posts"}) })

	config := ratelimiter.Config{
		Limit:  10,
		Burst:  5,
		Window: time.Minute,
	}

	result := ratelimiter.Result{
		Allowed:    true,
		Limit:      15,
		Remaining:  14,
		ResetAt:    time.Now().Add(time.Minute),
		RetryAfter: 0,
	}

	configProvider.On("GetConfig", mock.Anything, mock.Anything).Return(config, nil)
	limiter.On("Allow", mock.Anything, mock.Anything, config).Return(result, nil)

	paths := []string{"/api/v1/users", "/api/v1/posts"}
	
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodGet, path, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusOK, w.Code)
		})
	}
}