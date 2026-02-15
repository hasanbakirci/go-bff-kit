package errorx

import (
	"fmt"
	"net/http"
)

type ErrorCode string

const (
	ErrCodeInternal     ErrorCode = "INTERNAL_ERROR"
	ErrCodeBadRequest   ErrorCode = "BAD_REQUEST"
	ErrCodeNotFound     ErrorCode = "NOT_FOUND"
	ErrCodeDependency   ErrorCode = "DEPENDENCY_ERROR"
	ErrCodeUnauthorized ErrorCode = "UNAUTHORIZED"
)

// AppError is a custom error struct that implements the error interface.
type AppError struct {
	Code       ErrorCode
	Message    string
	StatusCode int
	Err        error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// Helper functions to create errors

func NewInternal(err error, msg string) *AppError {
	return &AppError{
		Code:       ErrCodeInternal,
		Message:    msg,
		StatusCode: http.StatusInternalServerError,
		Err:        err,
	}
}

func NewBadRequest(msg string) *AppError {
	return &AppError{
		Code:       ErrCodeBadRequest,
		Message:    msg,
		StatusCode: http.StatusBadRequest,
	}
}

func NewNotFound(msg string) *AppError {
	return &AppError{
		Code:       ErrCodeNotFound,
		Message:    msg,
		StatusCode: http.StatusNotFound,
	}
}

func NewDependencyError(err error, msg string) *AppError {
	return &AppError{
		Code:       ErrCodeDependency,
		Message:    msg,
		StatusCode: http.StatusBadGateway,
		Err:        err,
	}
}
