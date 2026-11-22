package user

import (
	"time"
	"uuid"
)

type AccessLevel int

var (
	DEFAULT AccessLevel = 0
	ADMIN   AccessLevel = 1
)

type User struct {
	ID          uuid.UUID   `json:"id"`
	TelegramID  int64       `json:"telegram_id"`
	Username    *string     `json:"username"`
	AccessLevel AccessLevel `json:"access_level"`
	Blocked     bool        `json:"blocked"`
	CreatedAt   time.Time   `json:"created_at"`
}
