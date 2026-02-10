package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"rate-limiter-doitpay/internal/entity"
	"rate-limiter-doitpay/internal/model"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Mock Usecase
type MockRateLimitConfigUsecase struct {
	mock.Mock
}

func (m *MockRateLimitConfigUsecase) CreateConfig(ctx context.Context, req model.CreateRateLimitConfigRequest) (*model.RateLimitConfigResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.RateLimitConfigResponse), args.Error(1)
}

func (m *MockRateLimitConfigUsecase) UpdateConfig(ctx context.Context, clientID string, req model.UpdateRateLimitConfigRequest) (*model.RateLimitConfigResponse, error) {
	args := m.Called(ctx, clientID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.RateLimitConfigResponse), args.Error(1)
}

func (m *MockRateLimitConfigUsecase) GetConfig(ctx context.Context, clientID string) (*model.RateLimitConfigResponse, error) {
	args := m.Called(ctx, clientID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.RateLimitConfigResponse), args.Error(1)
}

func (m *MockRateLimitConfigUsecase) GetAllConfigs(ctx context.Context) ([]model.RateLimitConfigResponse, error) {
	args := m.Called(ctx)
	return args.Get(0).([]model.RateLimitConfigResponse), args.Error(1)
}

func (m *MockRateLimitConfigUsecase) DeleteConfig(ctx context.Context, clientID string) error {
	args := m.Called(ctx, clientID)
	return args.Error(0)
}

func (m *MockRateLimitConfigUsecase) GetConfigForRateLimiter(ctx context.Context, clientID string) (entity.RateLimitConfig, error) {
	args := m.Called(ctx, clientID)
	return args.Get(0).(entity.RateLimitConfig), args.Error(1)
}

func setupHandlerTest() (*gin.Engine, *MockRateLimitConfigUsecase, *RateLimitConfigHandler) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	mockUsecase := new(MockRateLimitConfigUsecase)
	logger := logrus.New()
	logger.SetOutput(logrus.StandardLogger().Out)

	handler := NewRateLimitConfigHandler(logger, mockUsecase)

	return router, mockUsecase, handler
}

func TestRateLimitConfigHandler_CreateConfig_Success(t *testing.T) {
	router, mockUsecase, handler := setupHandlerTest()
	router.POST("/configs", handler.CreateConfig)

	reqBody := model.CreateRateLimitConfigRequest{
		ClientID:      "client123",
		MaxRequests:   200,
		WindowSeconds: 120,
		Burst:         30,
		Description:   "Test client",
	}

	response := &model.RateLimitConfigResponse{
		ClientID:      "client123",
		MaxRequests:   200,
		WindowSeconds: 120,
		Burst:         30,
		Description:   "Test client",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	mockUsecase.On("CreateConfig", mock.Anything, reqBody).Return(response, nil)

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest(http.MethodPost, "/configs", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var result model.RateLimitConfigResponse
	err := json.Unmarshal(w.Body.Bytes(), &result)
	require.NoError(t, err)
	assert.Equal(t, "client123", result.ClientID)
	assert.Equal(t, 200, result.MaxRequests)

	mockUsecase.AssertExpectations(t)
}

func TestRateLimitConfigHandler_CreateConfig_InvalidJSON(t *testing.T) {
	router, mockUsecase, handler := setupHandlerTest()
	router.POST("/configs", handler.CreateConfig)

	req, _ := http.NewRequest(http.MethodPost, "/configs", bytes.NewBuffer([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var errorResp model.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errorResp)
	require.NoError(t, err)
	assert.Equal(t, "invalid request body", errorResp.Error)

	mockUsecase.AssertNotCalled(t, "CreateConfig")
}

func TestRateLimitConfigHandler_CreateConfig_ValidationError(t *testing.T) {
	router, mockUsecase, handler := setupHandlerTest()
	router.POST("/configs", handler.CreateConfig)

	reqBody := model.CreateRateLimitConfigRequest{
		MaxRequests:   200,
		WindowSeconds: 120,
	}

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest(http.MethodPost, "/configs", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	mockUsecase.AssertNotCalled(t, "CreateConfig")
}

func TestRateLimitConfigHandler_UpdateConfig_Success(t *testing.T) {
	router, mockUsecase, handler := setupHandlerTest()
	router.PUT("/configs/:client_id", handler.UpdateConfig)

	maxRequests := 300
	reqBody := model.UpdateRateLimitConfigRequest{
		MaxRequests: &maxRequests,
	}

	response := &model.RateLimitConfigResponse{
		ClientID:      "client123",
		MaxRequests:   300,
		WindowSeconds: 120,
		Burst:         30,
		UpdatedAt:     time.Now(),
	}

	mockUsecase.On("UpdateConfig", mock.Anything, "client123", reqBody).Return(response, nil)

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest(http.MethodPut, "/configs/client123", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result model.RateLimitConfigResponse
	err := json.Unmarshal(w.Body.Bytes(), &result)
	require.NoError(t, err)
	assert.Equal(t, 300, result.MaxRequests)

	mockUsecase.AssertExpectations(t)
}

func TestRateLimitConfigHandler_UpdateConfig_NotFound(t *testing.T) {
	router, mockUsecase, handler := setupHandlerTest()
	router.PUT("/configs/:client_id", handler.UpdateConfig)

	maxRequests := 300
	reqBody := model.UpdateRateLimitConfigRequest{
		MaxRequests: &maxRequests,
	}

	mockUsecase.On("UpdateConfig", mock.Anything, "nonexistent", reqBody).Return(nil, entity.ErrConfigNotFound)

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest(http.MethodPut, "/configs/nonexistent", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	mockUsecase.AssertExpectations(t)
}

func TestRateLimitConfigHandler_GetConfig_Success(t *testing.T) {
	router, mockUsecase, handler := setupHandlerTest()
	router.GET("/configs/:client_id", handler.GetConfig)

	response := &model.RateLimitConfigResponse{
		ClientID:      "client123",
		MaxRequests:   200,
		WindowSeconds: 120,
		Burst:         30,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	mockUsecase.On("GetConfig", mock.Anything, "client123").Return(response, nil)

	req, _ := http.NewRequest(http.MethodGet, "/configs/client123", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result model.RateLimitConfigResponse
	err := json.Unmarshal(w.Body.Bytes(), &result)
	require.NoError(t, err)
	assert.Equal(t, "client123", result.ClientID)

	mockUsecase.AssertExpectations(t)
}

func TestRateLimitConfigHandler_GetConfig_NotFound(t *testing.T) {
	router, mockUsecase, handler := setupHandlerTest()
	router.GET("/configs/:client_id", handler.GetConfig)

	mockUsecase.On("GetConfig", mock.Anything, "nonexistent").Return(nil, entity.ErrConfigNotFound)

	req, _ := http.NewRequest(http.MethodGet, "/configs/nonexistent", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	mockUsecase.AssertExpectations(t)
}

func TestRateLimitConfigHandler_GetAllConfigs_Success(t *testing.T) {
	router, mockUsecase, handler := setupHandlerTest()
	router.GET("/configs", handler.GetAllConfigs)

	configs := []model.RateLimitConfigResponse{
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
	}

	mockUsecase.On("GetAllConfigs", mock.Anything).Return(configs, nil)

	req, _ := http.NewRequest(http.MethodGet, "/configs", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result model.RateLimitConfigListResponse
	err := json.Unmarshal(w.Body.Bytes(), &result)
	require.NoError(t, err)
	assert.Len(t, result.Configs, 2)
	assert.Equal(t, 2, result.Total)

	mockUsecase.AssertExpectations(t)
}

func TestRateLimitConfigHandler_GetAllConfigs_Empty(t *testing.T) {
	router, mockUsecase, handler := setupHandlerTest()
	router.GET("/configs", handler.GetAllConfigs)

	mockUsecase.On("GetAllConfigs", mock.Anything).Return([]model.RateLimitConfigResponse{}, nil)

	req, _ := http.NewRequest(http.MethodGet, "/configs", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result model.RateLimitConfigListResponse
	err := json.Unmarshal(w.Body.Bytes(), &result)
	require.NoError(t, err)
	assert.Empty(t, result.Configs)
	assert.Equal(t, 0, result.Total)

	mockUsecase.AssertExpectations(t)
}

func TestRateLimitConfigHandler_DeleteConfig_Success(t *testing.T) {
	router, mockUsecase, handler := setupHandlerTest()
	router.DELETE("/configs/:client_id", handler.DeleteConfig)

	mockUsecase.On("DeleteConfig", mock.Anything, "client123").Return(nil)

	req, _ := http.NewRequest(http.MethodDelete, "/configs/client123", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result model.SuccessResponse
	err := json.Unmarshal(w.Body.Bytes(), &result)
	require.NoError(t, err)
	assert.Contains(t, result.Message, "deleted successfully")

	mockUsecase.AssertExpectations(t)
}

func TestRateLimitConfigHandler_DeleteConfig_NotFound(t *testing.T) {
	router, mockUsecase, handler := setupHandlerTest()
	router.DELETE("/configs/:client_id", handler.DeleteConfig)

	mockUsecase.On("DeleteConfig", mock.Anything, "nonexistent").Return(entity.ErrConfigNotFound)

	req, _ := http.NewRequest(http.MethodDelete, "/configs/nonexistent", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)

	mockUsecase.AssertExpectations(t)
}

func TestRateLimitConfigHandler_HandleError_InternalError(t *testing.T) {
	router, mockUsecase, handler := setupHandlerTest()
	router.POST("/configs", handler.CreateConfig)

	reqBody := model.CreateRateLimitConfigRequest{
		ClientID:      "client123",
		MaxRequests:   200,
		WindowSeconds: 120,
	}

	mockUsecase.On("CreateConfig", mock.Anything, reqBody).Return(nil, errors.New("database connection failed"))

	body, _ := json.Marshal(reqBody)
	req, _ := http.NewRequest(http.MethodPost, "/configs", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var errorResp model.ErrorResponse
	err := json.Unmarshal(w.Body.Bytes(), &errorResp)
	require.NoError(t, err)
	assert.Equal(t, "internal server error", errorResp.Error)

	mockUsecase.AssertExpectations(t)
}