package subscription

import (
	"time"
	"uuid"
)

type Subscription struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	PlanID      uuid.UUID
	RemnawaveID *int
	URL         *string
	ExpiresAt   *time.Time
	CreatedAt   time.Time
}
