package user

import (
	"time"
	"uuid"
)

type AccessLevel int

const (
	Default AccessLevel = iota
	Admin
)

type User struct {
	ID          uuid.UUID   `json:"id"`
	TelegramID  int64       `json:"telegram_id"`
	Username    *string     `json:"username"`
	AccessLevel AccessLevel `json:"access_level"`
	Blocked     bool        `json:"blocked"`
	CreatedAt   time.Time   `json:"created_at"`
}
