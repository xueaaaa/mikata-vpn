package payment_gateway

import (
	"uuid"

	"github.com/shopspring/decimal"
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
	ExternalID uuid.UUID
	// Status     payment.PaymentStatus
}
