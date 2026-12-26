package notification

import (
	"time"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/service/notification"
)

type CreateNotificationRequestDTO struct {
	UserIDs []uuid.UUID                   `json:"user_ids" validate:"required,min=1,unique,dive,required"`
	Type    notification.NotificationType `json:"type" validate:"required,oneof=1 2 3 4"`
	Message string                        `json:"message" validate:"required"`
	SendAt  time.Time                     `json:"send_at" validate:"required"`
}

type CreateNotificationResponseDTO struct {
	ID uuid.UUID `json:"id"`
}

type GetNotificationRequestDTO struct {
	ID uuid.UUID `json:"id" validate:"required"`
}

type MarkSentNotificationRequestDTO struct {
	NotificationID uuid.UUID `json:"notification_id" validate:"required"`
	UserID         uuid.UUID `json:"user_id" validate:"required"`
}
