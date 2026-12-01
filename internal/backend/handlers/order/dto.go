package order

import "uuid"

type CreateOrderRequestDTO struct {
	PlanID          uuid.UUID `json:"plan_id" validate:"required"`
	PaymentMethodID uuid.UUID `json:"payment_method_id" validate:"required"`
}

type CreateOrderResponseDTO struct {
	ID uuid.UUID `json:"id"`
}
