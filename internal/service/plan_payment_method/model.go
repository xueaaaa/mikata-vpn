package plan_payment_method

import (
	"time"
	"uuid"

	"github.com/shopspring/decimal"
)

type PlanPaymentMethod struct {
	ID              uuid.UUID       `json:"id"`
	PlanID          uuid.UUID       `json:"plan_id"`
	PaymentMethodID uuid.UUID       `json:"payment_method_id"`
	Price           decimal.Decimal `json:"price"`
	Currency        string          `json:"currency"`
	IsActive        bool            `json:"is_active"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}
