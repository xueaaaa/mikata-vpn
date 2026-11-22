package user

import (
	"time"
	"uuid"
)

type User struct {
	ID         uuid.UUID
	TelegramID int64
	Username   *string
	CreatedAt  time.Time
}
