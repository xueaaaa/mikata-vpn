package order

import "uuid"

type CreateOrderRequestDTO struct {
	PlanID            uuid.UUID `json:"plan_id" validate:"required"`
	PaymentProviderID uuid.UUID `json:"payment_provider_id" validate:"required"`
}

type CreateOrderResponseDTO struct {
	ID uuid.UUID `json:"id"`
}

type GetOrderRequestDTO struct {
	ID uuid.UUID `json:"id" validate:"required"`
}

type PayRequestDTO struct {
	OrderID uuid.UUID `json:"order_id" validate:"required"`
}

type PayResponseDTO struct {
	InternalPaymentID uuid.UUID `json:"internal_payment_id"`
	PaymentURL        string    `json:"payment_url"`
}
