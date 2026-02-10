package model

import "time"


type CreateRateLimitConfigRequest struct {
	ClientID      string `json:"client_id" binding:"required"`
	MaxRequests   int    `json:"max_requests" binding:"required,min=1"`
	WindowSeconds int64  `json:"window_seconds" binding:"required,min=1"`
	Burst         int    `json:"burst" binding:"min=0"`
	Description   string `json:"description"`
}


type UpdateRateLimitConfigRequest struct {
	MaxRequests   *int    `json:"max_requests,omitempty" binding:"omitempty,min=1"`
	WindowSeconds *int64  `json:"window_seconds,omitempty" binding:"omitempty,min=1"`
	Burst         *int    `json:"burst,omitempty" binding:"omitempty,min=0"`
	Description   *string `json:"description,omitempty"`
}


type RateLimitConfigResponse struct {
	ClientID      string    `json:"client_id"`
	MaxRequests   int       `json:"max_requests"`
	WindowSeconds int64     `json:"window_seconds"`
	Burst         int       `json:"burst"`
	Description   string    `json:"description,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}


type RateLimitConfigListResponse struct {
	Configs []RateLimitConfigResponse `json:"configs"`
	Total   int                       `json:"total"`
}


type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message,omitempty"`
}


type SuccessResponse struct {
	Message string `json:"message"`
}