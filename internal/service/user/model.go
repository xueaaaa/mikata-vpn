package user

import (
	"time"
	"uuid"
)

type User struct {
	ID         uuid.UUID `json:"id"`
	TelegramID int64     `json:"telegram_id"`
	Username   *string   `json:"username"`
	CreatedAt  time.Time `json:"created_at"`
}
