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

	ErrPaymentProviderNotFound      = errors.New("payment provider not found")
	ErrPaymentProviderAlreadyExists = errors.New("payment provider already exists")

	ErrPaymentMethodNotFound      = errors.New("payment method not found")
	ErrPaymentMethodAlreadyExists = errors.New("payment method already exists")
	ErrLinkingPaymentMethod       = errors.New("payment provider with specified ID does not exist")

	ErrPlanNotFound        = errors.New("plan not found")
	ErrNoPlans             = errors.New("plans not added yet")
	ErrInvalidDevicesCount = errors.New("plan cannot have such a number of devices")
	ErrInvalidTrafficLimit = errors.New("plan cannot have such a traffic limit")
	ErrInvalidDurationDays = errors.New("plan cannot have such a duration")
)
