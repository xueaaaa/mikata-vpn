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
	ErrForbidden           = errors.New("you do not have permission to perform this action")

	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")

	ErrPaymentProviderNotFound      = errors.New("payment provider not found")
	ErrPaymentProviderAlreadyExists = errors.New("payment provider already exists")

	ErrPaymentMethodNotFound      = errors.New("payment method not found")
	ErrPaymentMethodAlreadyExists = errors.New("payment method already exists")
	ErrLinkingPaymentProvider     = errors.New("payment provider with specified ID does not exist")

	ErrPlanNotFound        = errors.New("plan not found")
	ErrNoPlans             = errors.New("plans not added yet")
	ErrInvalidDevicesCount = errors.New("plan cannot have such a number of devices")
	ErrInvalidTrafficLimit = errors.New("plan cannot have such a traffic limit")
	ErrInvalidDurationDays = errors.New("plan cannot have such a duration")

	ErrPlanPaymentMethodNotFound      = errors.New("plan payment method not found")
	ErrPlanPaymentMethodAlreadyExists = errors.New("plan payment method already exists")
	ErrInvalidPrice                   = errors.New("price must be greater than zero")
	ErrLinkingPlan                    = errors.New("plan with specified ID does not exist")
	ErrLinkingPaymentMethod           = errors.New("payment method with specified ID does not exist")

	ErrOrderNotFound          = errors.New("order not found")
	ErrNegativeOrderPrice     = errors.New("order price must be greater than or equal to zero")
	ErrOrderOptionUnavailable = errors.New("at the moment such order is unavailable")

	ErrPaymentNotFound = errors.New("payment not found")
)
