package errors

import (
	"errors"
	"time"
)

type ErrorResponse struct {
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

var (
	ErrReadingRequest      = errors.New("error reading request")
	ErrInternalServerError = errors.New("internal server error")

	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")

	ErrPaymentProviderAlreadyExists = errors.New("payment provider already exists")
)
