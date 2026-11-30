package payment_method

import "uuid"

type CreatePaymentMethodRequestDTO struct {
	ProviderID uuid.UUID `json:"provider_id" validate:"required"`
	Code       string    `json:"code" validate:"required,min=3,max=100"`
	Name       string    `json:"name" validate:"required,max=255"`
	IsActive   bool      `json:"is_active"`
}

type CreatePaymentMethodResponseDTO struct {
	ID uuid.UUID `json:"id"`
}

type GetPaymentMethodRequestDTO struct {
	ID uuid.UUID `json:"id" validate:"required"`
}

type ChangeNamePaymentMethodRequestDTO struct {
	ID      uuid.UUID `json:"id" validate:"required"`
	NewName string    `json:"new_name" validate:"required"`
}

type ChangeActivePaymentMethodRequestDTO struct {
	ID       uuid.UUID `json:"id" validate:"required"`
	IsActive *bool     `json:"is_active" validate:"required"`
}

type DeletePaymentMethodRequestDTO struct {
	ID uuid.UUID `json:"id" validate:"required"`
}
