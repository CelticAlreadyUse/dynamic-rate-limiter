package entity

import "time"


type RateLimitConfig struct {
	ClientID      string        `json:"client_id"`
	MaxRequests   int           `json:"max_requests"`
	WindowSeconds int64         `json:"window_seconds"`
	Burst         int           `json:"burst"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
	Description   string        `json:"description,omitempty"`
}


func (r *RateLimitConfig) Window() time.Duration {
	return time.Duration(r.WindowSeconds) * time.Second
}


func (r *RateLimitConfig) Validate() error {
	if r.ClientID == "" {
		return ErrInvalidClientID
	}
	if r.MaxRequests <= 0 {
		return ErrInvalidMaxRequests
	}
	if r.WindowSeconds <= 0 {
		return ErrInvalidWindowSeconds
	}
	if r.Burst < 0 {
		return ErrInvalidBurst
	}
	return nil
}

var (
	ErrInvalidClientID      = &AppError{Code: "INVALID_CLIENT_ID", Message: "client_id is required"}
	ErrInvalidMaxRequests   = &AppError{Code: "INVALID_MAX_REQUESTS", Message: "max_requests must be greater than 0"}
	ErrInvalidWindowSeconds = &AppError{Code: "INVALID_WINDOW_SECONDS", Message: "window_seconds must be greater than 0"}
	ErrInvalidBurst         = &AppError{Code: "INVALID_BURST", Message: "burst must be non-negative"}
	ErrConfigNotFound       = &AppError{Code: "CONFIG_NOT_FOUND", Message: "rate limit configuration not found"}
)

type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}