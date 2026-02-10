package usecase

import (
	"context"
	"errors"
	"rate-limiter-doitpay/internal/entity"
	"rate-limiter-doitpay/internal/model"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)


type MockRateLimitConfigRepository struct {
	mock.Mock
}

func (m *MockRateLimitConfigRepository) Create(ctx context.Context, config entity.RateLimitConfig) error {
	args := m.Called(ctx, config)
	return args.Error(0)
}

func (m *MockRateLimitConfigRepository) Update(ctx context.Context, config entity.RateLimitConfig) error {
	args := m.Called(ctx, config)
	return args.Error(0)
}

func (m *MockRateLimitConfigRepository) Get(ctx context.Context, clientID string) (*entity.RateLimitConfig, error) {
	args := m.Called(ctx, clientID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.RateLimitConfig), args.Error(1)
}

func (m *MockRateLimitConfigRepository) GetAll(ctx context.Context) ([]entity.RateLimitConfig, error) {
	args := m.Called(ctx)
	return args.Get(0).([]entity.RateLimitConfig), args.Error(1)
}

func (m *MockRateLimitConfigRepository) Delete(ctx context.Context, clientID string) error {
	args := m.Called(ctx, clientID)
	return args.Error(0)
}

func (m *MockRateLimitConfigRepository) Exists(ctx context.Context, clientID string) (bool, error) {
	args := m.Called(ctx, clientID)
	return args.Bool(0), args.Error(1)
}

func setupUsecaseTest() (*MockRateLimitConfigRepository, RateLimitConfigUsecase, *logrus.Logger) {
	mockRepo := new(MockRateLimitConfigRepository)
	logger := logrus.New()
	logger.SetOutput(logrus.StandardLogger().Out)

	uc := NewRateLimitConfigUsecase(mockRepo, logger, 100, 60, 20)

	return mockRepo, uc, logger
}

func TestRateLimitConfigUsecase_CreateConfig_Success(t *testing.T) {
	mockRepo, uc, _ := setupUsecaseTest()
	ctx := context.Background()

	req := model.CreateRateLimitConfigRequest{
		ClientID:      "client123",
		MaxRequests:   200,
		WindowSeconds: 120,
		Burst:         30,
		Description:   "Test client",
	}

	now := time.Now()
	createdConfig := &entity.RateLimitConfig{
		ClientID:      "client123",
		MaxRequests:   200,
		WindowSeconds: 120,
		Burst:         30,
		Description:   "Test client",
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	mockRepo.On("Create", ctx, mock.AnythingOfType("entity.RateLimitConfig")).Return(nil)
	mockRepo.On("Get", ctx, "client123").Return(createdConfig, nil)

	result, err := uc.CreateConfig(ctx, req)
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "client123", result.ClientID)
	assert.Equal(t, 200, result.MaxRequests)
	assert.Equal(t, int64(120), result.WindowSeconds)
	assert.Equal(t, 30, result.Burst)
	assert.Equal(t, "Test client", result.Description)

	mockRepo.AssertExpectations(t)
}

func TestRateLimitConfigUsecase_CreateConfig_RepositoryError(t *testing.T) {
	mockRepo, uc, _ := setupUsecaseTest()
	ctx := context.Background()

	req := model.CreateRateLimitConfigRequest{
		ClientID:      "client123",
		MaxRequests:   200,
		WindowSeconds: 120,
		Burst:         30,
	}

	mockRepo.On("Create", ctx, mock.AnythingOfType("entity.RateLimitConfig")).Return(errors.New("repository error"))

	result, err := uc.CreateConfig(ctx, req)
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to create config")

	mockRepo.AssertExpectations(t)
}

func TestRateLimitConfigUsecase_UpdateConfig_Success(t *testing.T) {
	mockRepo, uc, _ := setupUsecaseTest()
	ctx := context.Background()

	maxRequests := 300
	burst := 50
	description := "Updated description"

	req := model.UpdateRateLimitConfigRequest{
		MaxRequests: &maxRequests,
		Burst:       &burst,
		Description: &description,
	}

	existingConfig := &entity.RateLimitConfig{
		ClientID:      "client123",
		MaxRequests:   200,
		WindowSeconds: 120,
		Burst:         30,
		Description:   "Old description",
		CreatedAt:     time.Now().Add(-time.Hour),
		UpdatedAt:     time.Now().Add(-time.Hour),
	}

	updatedConfig := &entity.RateLimitConfig{
		ClientID:      "client123",
		MaxRequests:   300,
		WindowSeconds: 120,
		Burst:         50,
		Description:   "Updated description",
		CreatedAt:     existingConfig.CreatedAt,
		UpdatedAt:     time.Now(),
	}

	mockRepo.On("Get", ctx, "client123").Return(existingConfig, nil).Once()
	mockRepo.On("Update", ctx, mock.AnythingOfType("entity.RateLimitConfig")).Return(nil)
	mockRepo.On("Get", ctx, "client123").Return(updatedConfig, nil).Once()

	result, err := uc.UpdateConfig(ctx, "client123", req)
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 300, result.MaxRequests)
	assert.Equal(t, 50, result.Burst)
	assert.Equal(t, "Updated description", result.Description)

	mockRepo.AssertExpectations(t)
}

func TestRateLimitConfigUsecase_UpdateConfig_NotFound(t *testing.T) {
	mockRepo, uc, _ := setupUsecaseTest()
	ctx := context.Background()

	maxRequests := 300
	req := model.UpdateRateLimitConfigRequest{
		MaxRequests: &maxRequests,
	}

	mockRepo.On("Get", ctx, "nonexistent").Return(nil, entity.ErrConfigNotFound)

	result, err := uc.UpdateConfig(ctx, "nonexistent", req)
	assert.Error(t, err)
	assert.Nil(t, result)

	mockRepo.AssertExpectations(t)
}

func TestRateLimitConfigUsecase_UpdateConfig_PartialUpdate(t *testing.T) {
	mockRepo, uc, _ := setupUsecaseTest()
	ctx := context.Background()

	
	maxRequests := 500
	req := model.UpdateRateLimitConfigRequest{
		MaxRequests: &maxRequests,
	}

	existingConfig := &entity.RateLimitConfig{
		ClientID:      "client123",
		MaxRequests:   200,
		WindowSeconds: 120,
		Burst:         30,
		Description:   "Original",
		CreatedAt:     time.Now().Add(-time.Hour),
		UpdatedAt:     time.Now().Add(-time.Hour),
	}

	updatedConfig := &entity.RateLimitConfig{
		ClientID:      "client123",
		MaxRequests:   500,
		WindowSeconds: 120, 
		Burst:         30,  
		Description:   "Original",
		CreatedAt:     existingConfig.CreatedAt,
		UpdatedAt:     time.Now(),
	}

	mockRepo.On("Get", ctx, "client123").Return(existingConfig, nil).Once()
	mockRepo.On("Update", ctx, mock.AnythingOfType("entity.RateLimitConfig")).Return(nil)
	mockRepo.On("Get", ctx, "client123").Return(updatedConfig, nil).Once()

	result, err := uc.UpdateConfig(ctx, "client123", req)
	require.NoError(t, err)
	assert.Equal(t, 500, result.MaxRequests)
	assert.Equal(t, int64(120), result.WindowSeconds) 
	assert.Equal(t, 30, result.Burst)                 

	mockRepo.AssertExpectations(t)
}

func TestRateLimitConfigUsecase_GetConfig_Success(t *testing.T) {
	mockRepo, uc, _ := setupUsecaseTest()
	ctx := context.Background()

	config := &entity.RateLimitConfig{
		ClientID:      "client123",
		MaxRequests:   200,
		WindowSeconds: 120,
		Burst:         30,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	mockRepo.On("Get", ctx, "client123").Return(config, nil)

	result, err := uc.GetConfig(ctx, "client123")
	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "client123", result.ClientID)
	assert.Equal(t, 200, result.MaxRequests)

	mockRepo.AssertExpectations(t)
}

func TestRateLimitConfigUsecase_GetConfig_NotFound(t *testing.T) {
	mockRepo, uc, _ := setupUsecaseTest()
	ctx := context.Background()

	mockRepo.On("Get", ctx, "nonexistent").Return(nil, entity.ErrConfigNotFound)

	result, err := uc.GetConfig(ctx, "nonexistent")
	assert.Error(t, err)
	assert.Nil(t, result)

	mockRepo.AssertExpectations(t)
}

func TestRateLimitConfigUsecase_GetAllConfigs_Success(t *testing.T) {
	mockRepo, uc, _ := setupUsecaseTest()
	ctx := context.Background()

	configs := []entity.RateLimitConfig{
		{
			ClientID:      "client1",
			MaxRequests:   100,
			WindowSeconds: 60,
			Burst:         10,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		},
		{
			ClientID:      "client2",
			MaxRequests:   200,
			WindowSeconds: 120,
			Burst:         20,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		},
	}

	mockRepo.On("GetAll", ctx).Return(configs, nil)

	result, err := uc.GetAllConfigs(ctx)
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "client1", result[0].ClientID)
	assert.Equal(t, "client2", result[1].ClientID)

	mockRepo.AssertExpectations(t)
}

func TestRateLimitConfigUsecase_GetAllConfigs_Empty(t *testing.T) {
	mockRepo, uc, _ := setupUsecaseTest()
	ctx := context.Background()

	mockRepo.On("GetAll", ctx).Return([]entity.RateLimitConfig{}, nil)

	result, err := uc.GetAllConfigs(ctx)
	require.NoError(t, err)
	assert.Empty(t, result)

	mockRepo.AssertExpectations(t)
}

func TestRateLimitConfigUsecase_DeleteConfig_Success(t *testing.T) {
	mockRepo, uc, _ := setupUsecaseTest()
	ctx := context.Background()

	mockRepo.On("Delete", ctx, "client123").Return(nil)

	err := uc.DeleteConfig(ctx, "client123")
	require.NoError(t, err)

	mockRepo.AssertExpectations(t)
}

func TestRateLimitConfigUsecase_DeleteConfig_NotFound(t *testing.T) {
	mockRepo, uc, _ := setupUsecaseTest()
	ctx := context.Background()

	mockRepo.On("Delete", ctx, "nonexistent").Return(entity.ErrConfigNotFound)

	err := uc.DeleteConfig(ctx, "nonexistent")
	assert.Error(t, err)

	mockRepo.AssertExpectations(t)
}

func TestRateLimitConfigUsecase_GetConfigForRateLimiter_Success(t *testing.T) {
	mockRepo, uc, _ := setupUsecaseTest()
	ctx := context.Background()

	config := &entity.RateLimitConfig{
		ClientID:      "client123",
		MaxRequests:   200,
		WindowSeconds: 120,
		Burst:         30,
	}

	mockRepo.On("Get", ctx, "client123").Return(config, nil)

	result, err := uc.GetConfigForRateLimiter(ctx, "client123")
	require.NoError(t, err)
	assert.Equal(t, "client123", result.ClientID)
	assert.Equal(t, 200, result.MaxRequests)
	assert.Equal(t, int64(120), result.WindowSeconds)
	assert.Equal(t, 30, result.Burst)

	mockRepo.AssertExpectations(t)
}

func TestRateLimitConfigUsecase_GetConfigForRateLimiter_UseDefaults(t *testing.T) {
	mockRepo, uc, _ := setupUsecaseTest()
	ctx := context.Background()

	
	mockRepo.On("Get", ctx, "unknown-client").Return(nil, entity.ErrConfigNotFound)

	result, err := uc.GetConfigForRateLimiter(ctx, "unknown-client")
	require.NoError(t, err)
	assert.Equal(t, "unknown-client", result.ClientID)
	assert.Equal(t, 100, result.MaxRequests)      
	assert.Equal(t, int64(60), result.WindowSeconds) 
	assert.Equal(t, 20, result.Burst)             

	mockRepo.AssertExpectations(t)
}

func TestRateLimitConfigUsecase_GetConfigForRateLimiter_RepositoryError(t *testing.T) {
	mockRepo, uc, _ := setupUsecaseTest()
	ctx := context.Background()

	mockRepo.On("Get", ctx, "client123").Return(nil, errors.New("redis error"))

	result, err := uc.GetConfigForRateLimiter(ctx, "client123")
	assert.Error(t, err)
	assert.Equal(t, "", result.ClientID)

	mockRepo.AssertExpectations(t)
}