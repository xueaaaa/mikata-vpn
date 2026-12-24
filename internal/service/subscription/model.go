package subscription

import (
	"time"
	"uuid"
)

type Subscription struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	PlanID    uuid.UUID  `json:"plan_id"`
	URL       *string    `json:"url"`
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
}
