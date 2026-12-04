package order

import "uuid"

type CreateOrderRequestDTO struct {
	PlanID          uuid.UUID `json:"plan_id" validate:"required"`
	PaymentMethodID uuid.UUID `json:"payment_method_id" validate:"required"`
}

type CreateOrderResponseDTO struct {
	ID uuid.UUID `json:"id"`
}

type PayRequestDTO struct {
	OrderID uuid.UUID `json:"order_id" validate:"required"`
}

type PayResponseDTO struct {
	InternalPaymentID uuid.UUID `json:"internal_payment_id" validate:"required"`
}
