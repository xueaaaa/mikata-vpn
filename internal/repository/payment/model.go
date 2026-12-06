package payment

import (
	"time"
	"uuid"

	"github.com/shopspring/decimal"
)

type Payment struct {
	ID                  uuid.UUID
	OrderID             uuid.UUID
	PaymentProviderCode string
	ExternalPaymentID   *string
	PaymentURL          *string
	Price               decimal.Decimal
	Currency            string
	Status              int
	CreatedAt           time.Time
	UpdatedAt           time.Time
	PaidAt              *time.Time
}
