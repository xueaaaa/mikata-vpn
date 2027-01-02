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
	ErrLinkingPaymentProvider       = errors.New("payment provider with specified ID does not exist")

	ErrPlanNotFound        = errors.New("plan not found")
	ErrNoPlans             = errors.New("plans not added yet")
	ErrInvalidDevicesCount = errors.New("plan cannot have such a number of devices")
	ErrInvalidTrafficLimit = errors.New("plan cannot have such a traffic limit")
	ErrInvalidDurationDays = errors.New("plan cannot have such a duration")

	ErrPlanPaymentProviderNotFound      = errors.New("plan payment provider not found")
	ErrPlanPaymentProviderAlreadyExists = errors.New("plan payment provider already exists")
	ErrInvalidPrice                     = errors.New("price must be greater than zero")
	ErrLinkingPlan                      = errors.New("plan with specified ID does not exist")

	ErrOrderNotFound          = errors.New("order not found")
	ErrNegativeOrderPrice     = errors.New("order price must be greater than or equal to zero")
	ErrOrderOptionUnavailable = errors.New("at the moment such order is unavailable")
	ErrOrderNotApplicable     = errors.New("order is not applicable")

	ErrPaymentNotFound = errors.New("payment not found")

	ErrSubscriptionNotFound      = errors.New("subscription not found")
	ErrSubscriptionAlreadyExists = errors.New("subscription already exists")

	ErrTrialAlreadyExists = errors.New("only one active trial allowed")
	ErrTrialAlreadyUsed   = errors.New("trial already used")

	ErrPaymentGatewayCreate = errors.New("error creating payment in payment gateway")
	ErrVerifyingWebhook     = errors.New("webhook cannot be verified")

	ErrNotificationNotFound = errors.New("notification not found")

	ErrYookassaAuthorization = errors.New("unable to set up authorization for Yookassa, some required fields are missing")
)
