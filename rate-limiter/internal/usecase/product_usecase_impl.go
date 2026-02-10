package usecase

import (
	"context"
	"rate-limiter-doitpay/internal/entity"
	"rate-limiter-doitpay/internal/model"
	"rate-limiter-doitpay/internal/repository"
	"rate-limiter-doitpay/pkg/exception"
	"rate-limiter-doitpay/pkg/validator"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type ProductUsecase struct {
	validator *validator.Validator
	log *logrus.Logger
	repo repository.ItemRepository
}

func NewProductUsecase(validator *validator.Validator, log *logrus.Logger, repository repository.ItemRepository) ProductIUsecase {
	return &ProductUsecase{
		validator: validator,
		log: log,
		repo: repository,
	}
}

func (u *ProductUsecase) Create(ctx context.Context, body model.ItemRequest) (*model.ItemResponse, *exception.Exception) {
	if err := u.validator.Struct(body); err != nil {
		return nil, exception.BadRequest("invalid request body", err)
	}
	id := uuid.NewString()
	if err := u.repo.Create(ctx, entity.Item{ID:id,Name: body.Name,Price: body.Price}); err != nil {
		return nil, exception.InternalServerError("something went wrong when creating items",err)
	}

	return &model.ItemResponse{ID: id, Name: body.Name, Price: body.Price}, nil
}
func (u *ProductUsecase) Get(ctx context.Context, id string) (*model.ItemResponse, *exception.Exception) {
	res,err :=  u.repo.Get(ctx, id)
	if err !=nil{
		return nil, exception.NotFound("items not found", err)
	}
	return (*model.ItemResponse)(res),nil
}

func (u *ProductUsecase) Update(ctx context.Context, id string, req *model.ItemRequest) (*model.ItemResponse, *exception.Exception) {

	if err := u.validator.Struct(req); err != nil {
		return nil, exception.BadRequest("invalid request body", err)
	}

	item, err := u.repo.Get(ctx, id)
	if err != nil {
		return nil, exception.NotFound("items not found", err)
	}
	if err := u.repo.Update(ctx, *item); err != nil {
		return nil, exception.InternalServerError("something went wrong when updating items",err)
	}

	return &model.ItemResponse{ID: id, Name: req.Name, Price: req.Price} , nil
}

func (u *ProductUsecase) Delete(ctx context.Context, id string) *exception.Exception {
	err := u.repo.Delete(ctx, id)
	if err !=nil{
		return  exception.InternalServerError("something went wrong when deleting items",err)
	}
	return nil
}

func (u *ProductUsecase)List(ctx context.Context)([]model.ItemResponse, *exception.Exception){
	res,err := u.repo.GetAll(ctx)
	if err !=nil{
		return nil, exception.InternalServerError("something went wrong when listing items",err)
	}
	items := make([]model.ItemResponse, len(res))
	for i, item := range res {
		items[i] = model.ItemResponse{
			ID:    item.ID,
			Name:  item.Name,
			Price: item.Price,
		}
	}
	return items,nil
}