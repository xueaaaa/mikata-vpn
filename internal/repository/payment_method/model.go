package payment_method

import (
	"time"
	"uuid"
)

type PaymentMethod struct {
	ID         uuid.UUID
	ProviderID uuid.UUID
	Code       string
	Name       string
	IsActive   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
