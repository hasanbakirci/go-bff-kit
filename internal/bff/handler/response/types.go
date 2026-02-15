package response

import (
	"go-bff-kit/internal/service/product"
	"go-bff-kit/internal/service/user"
)

// Swagger wrappers

type MobileResponseWrapper struct {
	Success   bool                    `json:"success"`
	Message   string                  `json:"message,omitempty"`
	Data      *product.MobileResponse `json:"data,omitempty"`
	ErrorCode string                  `json:"error_code,omitempty"`
	RequestID string                  `json:"request_id,omitempty"`
}

type WebResponseWrapper struct {
	Success   bool                 `json:"success"`
	Message   string               `json:"message,omitempty"`
	Data      *product.WebResponse `json:"data,omitempty"`
	ErrorCode string               `json:"error_code,omitempty"`
	RequestID string               `json:"request_id,omitempty"`
}

type ProductListResponseWrapper struct {
	Success   bool              `json:"success"`
	Message   string            `json:"message,omitempty"`
	Data      []product.Product `json:"data,omitempty"`
	ErrorCode string            `json:"error_code,omitempty"`
	RequestID string            `json:"request_id,omitempty"`
}

type UserResponseWrapper struct {
	Success   bool       `json:"success"`
	Message   string     `json:"message,omitempty"`
	Data      *user.User `json:"data,omitempty"`
	ErrorCode string     `json:"error_code,omitempty"`
	RequestID string     `json:"request_id,omitempty"`
}

type UserListResponseWrapper struct {
	Success   bool        `json:"success"`
	Message   string      `json:"message,omitempty"`
	Data      []user.User `json:"data,omitempty"`
	ErrorCode string      `json:"error_code,omitempty"`
	RequestID string      `json:"request_id,omitempty"`
}
