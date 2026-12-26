package notification

import (
	"time"
	"uuid"
)

type NotificationType int

const (
	General NotificationType = iota + 1
	SubscriptionProcessed
	ApproachingPayment
)

type Notification struct {
	ID         uuid.UUID               `json:"id"`
	Recipients []NotificationRecipient `json:"recipients"`
	Type       NotificationType
	Message    string
	CreatedAt  time.Time
	SendAt     time.Time
}

type NotificationRecipient struct {
	NotificationID uuid.UUID
	UserID         uuid.UUID
	SentAt         *time.Time
}
