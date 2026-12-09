package payment_gateway

import (
	"uuid"

	"github.com/shopspring/decimal"
)

type PaymentStatus int

const (
	PaymentPending PaymentStatus = iota
	PaymentPaid
	PaymentFailed
	PaymentCancelled
	PaymentRefunded
	PaymentUnknown
)

type PaymentRequest struct {
	ID       uuid.UUID
	UserID   uuid.UUID
	Amount   decimal.Decimal
	Currency *string
}

type PaymentResponse struct {
	ExternalID string
	PaymentURL string
}

type WebhookEvent struct {
	ExternalID string
	Status     PaymentStatus
}
