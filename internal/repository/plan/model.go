package plan

import (
	"time"
	"uuid"
)

type Plan struct {
	ID               uuid.UUID
	Name             string
	Description      *string
	DevicesSupported int
	TrafficLimitGB   *int
	DurationDays     int
	IsActive         bool
	IsTrial          bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}
