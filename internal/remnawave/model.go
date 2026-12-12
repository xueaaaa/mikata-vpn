package remnawave

import (
	"time"
	"uuid"
)

type APIToken struct {
	UUID      uuid.UUID `json:"uuid"`
	Name      string    `json:"name"`
	Token     string    `json:"token"`
	ExpireAt  time.Time `json:"expireAt"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type APIError struct {
	Timestamp time.Time `json:"timestamp"`
	Path      string    `json:"path"`
	Message   string    `json:"message"`
	ErrorCode string    `json:"errorCode"`
}

func (t APIToken) Valid() bool {
	return time.Now().Before(t.ExpireAt)
}
