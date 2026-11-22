package user

import (
	"time"
	"uuid"
)

type User struct {
	ID          uuid.UUID
	TelegramID  int64
	Username    *string
	AccessLevel int
	Blocked     bool
	CreatedAt   time.Time
}
