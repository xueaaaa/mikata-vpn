package plan_payment_provider

import (
	"time"
	"uuid"

	"github.com/shopspring/decimal"
)

type PlanPaymentProvider struct {
	ID                uuid.UUID
	PlanID            uuid.UUID
	PaymentProviderID uuid.UUID
	Price             decimal.Decimal
	Currency          string
	IsActive          bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
