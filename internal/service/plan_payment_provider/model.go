package plan_payment_provider

import (
	"time"
	"uuid"

	"github.com/shopspring/decimal"
)

type PlanPaymentProvider struct {
	ID                uuid.UUID       `json:"id"`
	PlanID            uuid.UUID       `json:"plan_id"`
	PaymentProviderID uuid.UUID       `json:"payment_provider_id"`
	Price             decimal.Decimal `json:"price"`
	Currency          string          `json:"currency"`
	IsActive          bool            `json:"is_active"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}
