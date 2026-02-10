package usecase

import (
	"context"
	"rate-limiter-doitpay/internal/model"
	"rate-limiter-doitpay/pkg/exception"
)

type ProductIUsecase interface {
	Create(ctx context.Context, body model.ItemRequest)(*model.ItemResponse, *exception.Exception)
   	Get(ctx context.Context, id string) (*model.ItemResponse,*exception.Exception)
    Update(ctx context.Context, id string,item *model.ItemRequest)(*model.ItemResponse, *exception.Exception)
    Delete(ctx context.Context, id string)(*exception.Exception)
	List(ctx context.Context)([]model.ItemResponse, *exception.Exception)
}