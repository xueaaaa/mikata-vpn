package payment_provider

import "uuid"

type CreatePaymentProviderRequestDTO struct {
	Code     string `json:"code" validate:"required,min=3"`
	Name     string `json:"name" validate:"required"`
	IsActive bool   `json:"is_active"`
}

type CreatePaymentProviderResponseDTO struct {
	ID uuid.UUID `json:"id"`
}

type GetPaymentProviderRequestDTO struct {
	Code string `json:"code" validate:"required,min=3"`
}

type ChangeNamePaymentProviderRequestDTO struct {
	Code    string `json:"code" validate:"required,min=3"`
	NewName string `json:"new_name" validate:"required"`
}

type ChangeActivePaymentProviderRequestDTO struct {
	Code     string `json:"code" validate:"required,min=3"`
	IsActive *bool  `json:"is_active" validate:"required"`
}

type DeletePaymentProviderDTO struct {
	Code string `json:"code" validate:"required,min=3"`
}
