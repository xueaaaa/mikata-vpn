package payment_gateway

import (
	"uuid"

	"github.com/shopspring/decimal"
	"github.com/xueaaaa/mikata-vpn/internal/service/payment"
)

type PaymentRequest struct {
	ID       uuid.UUID
	UserID   uuid.UUID
	Amount   decimal.Decimal
	Currency *string
}

type PaymentResponse struct {
	ExternalID uuid.UUID
	PaymentURL string
}

type WebhookEvent struct {
	ExternalID uuid.UUID
	Status     payment.PaymentStatus
}
