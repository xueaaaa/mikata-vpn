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
	ID                  uuid.UUID       `json:"id"`
	OrderID             uuid.UUID       `json:"order_id"`
	PaymentProviderCode string          `json:"payment_provider_code"`
	ExternalPaymentID   *string         `json:"external_payment_id"`
	PaymentURL          *string         `json:"payment_url"`
	Price               decimal.Decimal `json:"price"`
	Currency            string          `json:"currency"`
	Status              PaymentStatus   `json:"status"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
	PaidAt              *time.Time      `json:"paid_at"`
}
