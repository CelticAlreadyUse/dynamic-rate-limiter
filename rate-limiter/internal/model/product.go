package model

type Product struct {
	Name        string
	Price       int
	Description string
}
type ItemRequest struct {
	Name  string `json:"name" validate:"required"`
	Price int    `json:"price" validate:"required,min=1"`
}
type ItemResponse struct {
	ID    string `json:"id" validate:"required"`
	Name  string `json:"name" validate:"required"`
	Price int    `json:"price" validate:"required,min=1"`
}