package notification

import (
	"time"
	"uuid"
)

type Notification struct {
	ID         uuid.UUID
	Recipients []NotificationRecipient
	Type       int
	Message    string
	CreatedAt  time.Time
	SendAt     time.Time
}

type NotificationRecipient struct {
	NotificationID uuid.UUID
	UserID         uuid.UUID
	TelegramID     int64
	SentAt         *time.Time
}
