package order

import (
	"time"
	"uuid"

	"github.com/shopspring/decimal"
)

type Order struct {
	ID                    uuid.UUID
	UserID                uuid.UUID
	TelegramID            int64
	PlanID                uuid.UUID
	PaymentProviderID     uuid.UUID
	SubscriptionID        *uuid.UUID
	Price                 decimal.Decimal
	Currency              string
	DevicesSupported      int
	TrafficLimitGB        *int
	DurationDays          int
	Status                int
	CreatedAt             time.Time
	UpdatedAt             time.Time
	PaidAt                *time.Time
	SubscriptionAppliedAt *time.Time
	RemnawaveSyncedAt     *time.Time
}
