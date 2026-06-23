package model

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidToken         = errors.New("invalid or expired token")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrNotFound             = errors.New("not found")
	ErrEmailAlreadyOccupied = errors.New("email is occupied by another user")
)

type ApiError struct {
	Err error `json:"-"`

	Category string `json:"category"`
	Code     int    `json:"code"`
	Message  string `json:"message"`
}

func NewApiError(err error, code int, category string) *ApiError {
	return &ApiError{
		Err:      err,
		Code:     code,
		Message:  err.Error(),
		Category: category,
	}
}

func (r *ApiError) Error() string {
	return fmt.Sprintf("%v", r.Err)
}
