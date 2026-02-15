package common

type BaseResponse[T any] struct {
	Success   bool   `json:"success"`
	Message   string `json:"message,omitempty"`
	Data      T      `json:"data,omitempty"`
	ErrorCode string `json:"error_code,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

func SuccessResponse[T any](data T, message string) BaseResponse[T] {
	return BaseResponse[T]{
		Success: true,
		Message: message,
		Data:    data,
	}
}

func ErrorResponse(message string, code string) BaseResponse[any] {
	return BaseResponse[any]{
		Success:   false,
		Message:   message,
		ErrorCode: code,
	}
}
