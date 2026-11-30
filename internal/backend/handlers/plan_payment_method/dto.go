package plan_payment_method

import (
	"uuid"

	"github.com/shopspring/decimal"
)

type CreatePlanPaymentMethodRequestDTO struct {
	PlanID          uuid.UUID        `json:"plan_id" validate:"required"`
	PaymentMethodID uuid.UUID        `json:"payment_method_id" validate:"required"`
	Price           *decimal.Decimal `json:"price" validate:"required"`
	Currency        string           `json:"currency" validate:"required,len=3"`
	IsActive        bool             `json:"is_active"`
}

type CreatePlanPaymentMethodResponseDTO struct {
	ID uuid.UUID `json:"id"`
}

type GetPlanPaymentMethodRequestDTO struct {
	ID uuid.UUID `json:"id" validate:"required"`
}

type GetForPlanPlanPaymentMethodRequestDTO struct {
	PlanID uuid.UUID `json:"plan_id" validate:"required"`
}

type ChangePricePlanPaymentMethodRequestDTO struct {
	ID       uuid.UUID        `json:"id" validate:"required"`
	NewPrice *decimal.Decimal `json:"new_price" validate:"required"`
}

type ChangeCurrencyPlanPaymentMethodRequestDTO struct {
	ID          uuid.UUID `json:"id" validate:"required"`
	NewCurrency string    `json:"new_currency" validate:"required,len=3"`
}

type ChangeActivePlanPaymentMethodRequestDTO struct {
	ID       uuid.UUID `json:"id" validate:"required"`
	IsActive *bool     `json:"is_active" validate:"required"`
}

type DeletePlanPaymentMethodRequestDTO struct {
	ID uuid.UUID `json:"id" validate:"required"`
}
