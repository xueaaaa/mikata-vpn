package order

import (
	"time"
	"uuid"

	"github.com/shopspring/decimal"
)

type OrderStatus int

const (
	OrderPending OrderStatus = iota
	OrderPaid
	OrderCancelled
	OrderExpired
)

type Order struct {
	ID                uuid.UUID       `json:"id"`
	UserID            uuid.UUID       `json:"user_id"`
	PlanID            uuid.UUID       `json:"plan_id"`
	PaymentProviderID uuid.UUID       `json:"payment_provider_id"`
	Price             decimal.Decimal `json:"price"`
	Currency          string          `json:"currency"`
	DevicesSupported  int             `json:"devices_supported"`
	TrafficLimitGB    *int            `json:"traffic_limit_gb"`
	DurationDays      int             `json:"duration_days"`
	Status            OrderStatus     `json:"status"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
	SubscriptionURL   *string         `json:"subscription_url"`
	PaidAt            *time.Time      `json:"paid_at"`
}
