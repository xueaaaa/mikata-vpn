package subscription

import "uuid"

type TrialResponseDTO struct {
	ID uuid.UUID `json:"id"`
}

type GetSubscriptionRequestDTO struct {
	ID uuid.UUID `json:"id" validate:"required"`
}

type GetByOrderSubscriptionRequestDTO struct {
	OrderID uuid.UUID `json:"order_id" validate:"required"`
}

type RenewSubscriptionRequestDTO struct {
	ID                uuid.UUID `json:"id" validate:"required"`
	PaymentProviderID uuid.UUID `json:"payment_provider_id" validate:"required"`
}

type RenewSubscriptionResponseDTO struct {
	OrderID uuid.UUID `json:"order_id"`
}
