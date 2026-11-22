package user

import "uuid"

type CreateUserRequestDTO struct {
	TelegramID int64   `json:"telegram_id"`
	Username   *string `json:"username"`
}

type CreateUserResponseDTO struct {
	ID uuid.UUID `json:"id"`
}

type GetUserRequestDTO struct {
	TelegramID int64 `json:"telegram_id"`
}
