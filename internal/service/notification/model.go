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
	SubscriptionExpired
)

type Notification struct {
	ID         uuid.UUID               `json:"id"`
	Recipients []NotificationRecipient `json:"recipients"`
	Type       NotificationType        `json:"type"`
	Message    string                  `json:"message"`
	CreatedAt  time.Time               `json:"created_at"`
	SendAt     time.Time               `json:"send_at"`
}

type NotificationRecipient struct {
	NotificationID uuid.UUID  `json:"notification_id"`
	UserID         uuid.UUID  `json:"user_id"`
	TelegramID     int64      `json:"telegram_id"`
	SentAt         *time.Time `json:"sent_at"`
}
