package payment_provider

import "uuid"

type CreatePaymentProviderRequestDTO struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

type CreatePaymentProviderResponseDTO struct {
	ID uuid.UUID `json:"id"`
}

type GetPaymentProviderRequestDTO struct {
	Code string `json:"code"`
}
