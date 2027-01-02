package plan

import (
	"time"
	"uuid"
)

type Plan struct {
	ID               uuid.UUID     `json:"id"`
	Name             string        `json:"name"`
	Description      *string       `json:"description"`
	DevicesSupported int           `json:"devices_supported"`
	TrafficLimitGB   *int          `json:"traffic_limit"`
	Duration         time.Duration `json:"duration"`
	IsActive         bool          `json:"is_active"`
	IsTrial          bool          `json:"is_trial"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
}
