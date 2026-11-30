package payment

import (
	"time"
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
)

type Payment struct {
	ID                uuid.UUID       `json:"id"`
	OrderID           uuid.UUID       `json:"order_id"`
	PaymentMethodID   uuid.UUID       `json:"payment_method_id"`
	ExternalPaymentID *string         `json:"external_payment_id"`
	Price             decimal.Decimal `json:"price"`
	Currency          string          `json:"currency"`
	Status            PaymentStatus   `json:"status"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
	PaidAt            *time.Time      `json:"paid_at"`
}
