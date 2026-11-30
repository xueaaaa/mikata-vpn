package payment

import (
	"time"
	"uuid"

	"github.com/shopspring/decimal"
)

type Payment struct {
	ID                uuid.UUID
	OrderID           uuid.UUID
	PaymentMethodID   uuid.UUID
	ExternalPaymentID *string
	Price             decimal.Decimal
	Currency          string
	Status            int
	CreatedAt         time.Time
	UpdatedAt         time.Time
	PaidAt            *time.Time
}
