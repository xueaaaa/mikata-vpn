package plan_payment_provider

import (
	"uuid"

	"github.com/shopspring/decimal"
)

type CreatePlanPaymentProviderRequestDTO struct {
	PlanID            uuid.UUID        `json:"plan_id" validate:"required"`
	PaymentProviderID uuid.UUID        `json:"payment_provider_id" validate:"required"`
	Price             *decimal.Decimal `json:"price" validate:"required"`
	Currency          string           `json:"currency" validate:"required,len=3"`
	IsActive          bool             `json:"is_active"`
}

type CreatePlanPaymentProviderResponseDTO struct {
	ID uuid.UUID `json:"id"`
}

type GetPlanPaymentProviderRequestDTO struct {
	ID uuid.UUID `json:"id" validate:"required"`
}

type GetForPlanPlanPaymentProviderRequestDTO struct {
	PlanID uuid.UUID `json:"plan_id" validate:"required"`
}

type ChangePricePlanPaymentProviderRequestDTO struct {
	ID       uuid.UUID        `json:"id" validate:"required"`
	NewPrice *decimal.Decimal `json:"new_price" validate:"required"`
}

type ChangeCurrencyPlanPaymentProviderRequestDTO struct {
	ID          uuid.UUID `json:"id" validate:"required"`
	NewCurrency string    `json:"new_currency" validate:"required,len=3"`
}

type ChangeActivePlanPaymentProviderRequestDTO struct {
	ID       uuid.UUID `json:"id" validate:"required"`
	IsActive *bool     `json:"is_active" validate:"required"`
}

type DeletePlanPaymentProviderRequestDTO struct {
	ID uuid.UUID `json:"id" validate:"required"`
}
