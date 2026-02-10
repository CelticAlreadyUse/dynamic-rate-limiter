package usecase

import (
	"context"
	"rate-limiter-doitpay/internal/entity"
	"rate-limiter-doitpay/internal/model"
	"rate-limiter-doitpay/pkg/validator"
	mocks "rate-limiter-doitpay/test/mock"
	"testing"
 "github.com/stretchr/testify/mock"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
)

func TestProductUsecase_Create_Success(t *testing.T) {
	mockRepo := new(mocks.MockItemRepository)
	log := logrus.New()
	val := validator.NewValidator()

	usecase := NewProductUsecase(val, log, mockRepo)

	req := model.ItemRequest{
		Name:  "Laptop",
		Price: 1000,
	}

	mockRepo.
		On("Create", context.Background(), mock.AnythingOfType("entity.Item")).
		Return(nil)

	res, err := usecase.Create(context.Background(), req)

	assert.Nil(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, "Laptop", res.Name)
	assert.Equal(t, 1000, res.Price)

	mockRepo.AssertExpectations(t)
}
func TestProductUsecase_Create_ValidationError(t *testing.T) {
	mockRepo := new(mocks.MockItemRepository)
	log := logrus.New()
	val := validator.NewValidator()

	usecase := NewProductUsecase(val, log, mockRepo)

	req := model.ItemRequest{}

	res, err := usecase.Create(context.Background(), req)

	assert.Nil(t, res)
	assert.NotNil(t, err)
	assert.Equal(t, 400, err.StatusCode)
}
func TestProductUsecase_Get_Success(t *testing.T) {
	mockRepo := new(mocks.MockItemRepository)
	log := logrus.New()
	val := validator.NewValidator()

	usecase := NewProductUsecase(val, log, mockRepo)

	item := &entity.Item{
		ID:    "123",
		Name:  "Mouse",
		Price: 50,
	}

	mockRepo.
		On("Get", context.Background(), "123").
		Return(item, nil)

	res, err := usecase.Get(context.Background(), "123")

	assert.Nil(t, err)
	assert.NotNil(t, res)
	assert.Equal(t, "Mouse", res.Name)
}

func TestProductUsecase_Get_NotFound(t *testing.T) {
	mockRepo := new(mocks.MockItemRepository)
	log := logrus.New()
	val := validator.NewValidator()

	usecase := NewProductUsecase(val, log, mockRepo)

	mockRepo.
		On("Get", context.Background(), "123").
		Return(nil, assert.AnError)

	res, err := usecase.Get(context.Background(), "123")

	assert.Nil(t, res)
	assert.NotNil(t, err)
	assert.Equal(t, 404, err.StatusCode)
}
func TestProductUsecase_Update_Success(t *testing.T) {
	mockRepo := new(mocks.MockItemRepository)
	log := logrus.New()
	val := validator.NewValidator()

	usecase := NewProductUsecase(val, log, mockRepo)

	req := &model.ItemRequest{
		Name:  "Keyboard",
		Price: 200,
	}

	existing := &entity.Item{
		ID:    "123",
		Name:  "Old",
		Price: 100,
	}

	mockRepo.
		On("Get", context.Background(), "123").
		Return(existing, nil)

	mockRepo.
		On("Update", context.Background(), *existing).
		Return(nil)

	res, err := usecase.Update(context.Background(), "123", req)

	assert.Nil(t, err)
	assert.Equal(t, "Keyboard", res.Name)
}

func TestProductUsecase_Delete_Success(t *testing.T) {
	mockRepo := new(mocks.MockItemRepository)
	log := logrus.New()
	val := validator.NewValidator()

	usecase := NewProductUsecase(val, log, mockRepo)

	mockRepo.
		On("Delete", context.Background(), "123").
		Return(nil)

	err := usecase.Delete(context.Background(), "123")

	assert.Nil(t, err)
}
