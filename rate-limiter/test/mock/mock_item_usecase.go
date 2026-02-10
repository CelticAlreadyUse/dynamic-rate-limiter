package mocks

import (
	"context"
	"rate-limiter-doitpay/internal/model"
	"rate-limiter-doitpay/pkg/exception"

	"github.com/stretchr/testify/mock"
)

type MockProductUsecase struct {
	mock.Mock
}

func (m *MockProductUsecase) Create(ctx context.Context, body model.ItemRequest) (*model.ItemResponse, *exception.Exception) {
	args := m.Called(ctx, body)

	if args.Get(0) == nil {
		return nil, args.Get(1).(*exception.Exception)
	}

	return args.Get(0).(*model.ItemResponse), nil
}

func (m *MockProductUsecase) Get(ctx context.Context, id string) (*model.ItemResponse, *exception.Exception) {
	args := m.Called(ctx, id)

	if args.Get(0) == nil {
		return nil, args.Get(1).(*exception.Exception)
	}

	return args.Get(0).(*model.ItemResponse), nil
}

func (m *MockProductUsecase) Update(ctx context.Context, id string, req *model.ItemRequest) (*model.ItemResponse, *exception.Exception) {
	args := m.Called(ctx, id, req)

	if args.Get(0) == nil {
		return nil, args.Get(1).(*exception.Exception)
	}

	return args.Get(0).(*model.ItemResponse), nil
}

func (m *MockProductUsecase) Delete(ctx context.Context, id string) *exception.Exception {
	args := m.Called(ctx, id)

	if args.Get(0) == nil {
		return nil
	}

	return args.Get(0).(*exception.Exception)
}
func (m *MockProductUsecase) List(ctx context.Context) ([]model.ItemResponse, *exception.Exception) {
	args := m.Called(ctx)

	if args.Get(0) == nil {
		return nil, args.Get(1).(*exception.Exception)
	}

	return args.Get(0).([]model.ItemResponse), nil
}