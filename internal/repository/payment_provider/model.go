package payment_provider

import (
	"time"
	"uuid"
)

type PaymentProvider struct {
	ID        uuid.UUID
	Code      string
	Name      string
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
