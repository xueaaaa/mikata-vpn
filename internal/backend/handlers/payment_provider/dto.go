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

type ChangeNamePaymentProviderRequestDTO struct {
	Code    string `json:"code"`
	NewName string `json:"new_name"`
}

type ChangeActivePaymentProviderRequestDTO struct {
	Code     string `json:"code"`
	IsActive bool   `json:"is_active"`
}

type DeletePaymentProviderDTO struct {
	Code string `json:"code"`
}
