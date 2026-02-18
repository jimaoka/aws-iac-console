package domain

import "fmt"

type ErrorCode string

const (
	ErrorCodeNotFound       ErrorCode = "NOT_FOUND"
	ErrorCodeAlreadyExists  ErrorCode = "ALREADY_EXISTS"
	ErrorCodeInvalidRequest ErrorCode = "INVALID_REQUEST"
	ErrorCodeInvalidType    ErrorCode = "INVALID_TYPE"
	ErrorCodeInternal       ErrorCode = "INTERNAL_ERROR"
	ErrorCodeGitHub         ErrorCode = "GITHUB_ERROR"
)

type AppError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func NewNotFoundError(msg string) *AppError {
	return &AppError{Code: ErrorCodeNotFound, Message: msg}
}

func NewAlreadyExistsError(msg string) *AppError {
	return &AppError{Code: ErrorCodeAlreadyExists, Message: msg}
}

func NewInvalidRequestError(msg string) *AppError {
	return &AppError{Code: ErrorCodeInvalidRequest, Message: msg}
}

func NewInvalidTypeError(msg string) *AppError {
	return &AppError{Code: ErrorCodeInvalidType, Message: msg}
}

func NewInternalError(msg string) *AppError {
	return &AppError{Code: ErrorCodeInternal, Message: msg}
}

func NewGitHubError(msg string) *AppError {
	return &AppError{Code: ErrorCodeGitHub, Message: msg}
}
