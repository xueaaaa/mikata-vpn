package remnawave

import (
	"time"
	"uuid"
)

type UserStatus string

const (
	Active   UserStatus = "ACTIVE"
	Disabled            = "DISABLED"
	Limited             = "LIMITED"
	Expired             = "EXPIRED"
)

type APIToken struct {
	UUID      uuid.UUID `json:"uuid"`
	Name      string    `json:"name"`
	Token     string    `json:"token"`
	ExpireAt  time.Time `json:"expireAt"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (t APIToken) Valid() bool {
	return time.Now().Before(t.ExpireAt)
}

type APIError struct {
	Timestamp time.Time `json:"timestamp"`
	Path      string    `json:"path"`
	Message   string    `json:"message"`
	ErrorCode string    `json:"errorCode"`
}

type LoginSuperadminRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type IssueTokenRequest struct {
	Name          string   `json:"name"`
	ExpiresInDays int      `json:"expiresInDays"`
	Scopes        []string `json:"scopes"`
}

type CreateUserRequest struct {
	Username          string     `json:"username"`
	Status            UserStatus `json:"status"`
	TrafficLimitBytes int64      `json:"trafficLimitBytes"`
	ExpireAt          time.Time  `json:"expireAt"`
	TelegramID        int64      `json:"telegramId"`
	HWIDDeviceLimit   int        `json:"hwidDeviceLimit"`
}

type UpdateExpirationRequest struct {
	ID       int       `json:"id"`
	ExpireAt time.Time `json:"expireAt"`
}
