package exception

import (
	"net/http"
)

// Exception holds error response info.
type Exception struct {
	StatusCode int         `json:"status_code"`
	Message    string      `json:"message"`
	Error      interface{} `json:"error,omitempty"`
}

func parseError(err any) any {
	switch v := err.(type) {
	case error:
		return v.Error()
	case nil:
		return nil
	default:
		return v
	}
}

// 400 Bad Request
func BadRequest(message string, err any) *Exception {
	return &Exception{
		StatusCode: http.StatusBadRequest,
		Message:    message,
		Error:      parseError(err),
	}
}

// 401 Unauthorized
func Unauthorized(message string, err any) *Exception {
	return &Exception{
		StatusCode: http.StatusUnauthorized,
		Message:    message,
		Error:      parseError(err),
	}
}

// 403 Forbidden
func Forbidden(message string, err any) *Exception {
	return &Exception{
		StatusCode: http.StatusForbidden,
		Message:    message,
		Error:      parseError(err),
	}
}

// 404 Not Found
func NotFound(message string, err any) *Exception {
	return &Exception{
		StatusCode: http.StatusNotFound,
		Message:    message,
		Error:      parseError(err),
	}
}

// 409 Conflict
func Conflict(message string, err any) *Exception {
	return &Exception{
		StatusCode: http.StatusConflict,
		Message:    message,
		Error:      parseError(err),
	}
}

// 500 Internal Server
func InternalServerError(message string, err any) *Exception {
	return &Exception{
		StatusCode: http.StatusInternalServerError,
		Message:    message,
		Error:      parseError(err),
	}
}

func UnprocessableEntity(errors map[string][]string, message ...string) *Exception {
	msg := "The given data was invalid."
	if len(message) > 0 && message[0] != "" {
		msg = message[0]
	}
	return &Exception{
		StatusCode: http.StatusUnprocessableEntity,
		Message:    msg,
		Error:      errors,
	}
}
