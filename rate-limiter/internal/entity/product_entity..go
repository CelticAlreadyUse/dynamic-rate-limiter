package entity

type Item struct {
    ID    string `json:"id" validate:"required"`
    Name  string `json:"name" validate:"required"`
    Price int    `json:"price" validate:"required,min=1"`
}