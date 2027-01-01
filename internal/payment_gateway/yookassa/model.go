package yookassa

import (
	"time"

	"github.com/shopspring/decimal"
)

type Payment struct {
	ID           string               `json:"id"`
	Status       string               `json:"status"`
	Amount       Amount               `json:"amount"`
	Confirmation ConfirmationResponse `json:"confirmation"`
	Paid         bool                 `json:"paid"`
	CreatedAt    time.Time            `json:"created_at"`
	CapturedAt   time.Time            `json:"captured_at"`
}

type PaymentRequest struct {
	Amount             Amount              `json:"amount"`
	Confirmation       ConfirmationRequest `json:"confirmation"`
	Capture            bool                `json:"capture"`
	Description        *string             `json:"description,omitempty"`
	PaymentMethodData  *PaymentMethodData  `json:"payment_method_data,omitempty"`
	AntifraudData      *AntifraudData      `json:"antifraud_data,omitempty"`
	MerchantCustomerID *string             `json:"merchant_customer_id,omitempty"`
}

type Amount struct {
	Value    decimal.Decimal `json:"value"`
	Currency string          `json:"currency"`
}

type PaymentMethodData struct {
	Type string `json:"type"`
}

type AntifraudData struct {
	MerchantCustomerID string `json:"merchant_customer_id"`
}

type ConfirmationRequest struct {
	Type      string `json:"type"`
	ReturnURL string `json:"return_url"`
}

type ConfirmationResponse struct {
	Type            string `json:"type"`
	ConfirmationURL string `json:"confirmation_url"`
}
