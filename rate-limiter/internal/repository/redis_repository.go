package repository

import (
	"context"
	"rate-limiter-doitpay/internal/entity"
)

type ItemRepository interface {
	Create(ctx context.Context, item entity.Item) error
	Get(ctx context.Context, id string) (*entity.Item, error)
	Update(ctx context.Context, item entity.Item) error
	Delete(ctx context.Context, id string) error
	GetAll(ctx context.Context) ([]entity.Item, error)
}
