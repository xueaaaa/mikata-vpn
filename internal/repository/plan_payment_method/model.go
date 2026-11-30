package plan_payment_method

import (
	"time"
	"uuid"

	"github.com/shopspring/decimal"
)

type PlanPaymentMethod struct {
	ID              uuid.UUID
	PlanID          uuid.UUID
	PaymentMethodID uuid.UUID
	Price           decimal.Decimal
	Currency        string
	IsActive        bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
