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

type ChangeUsernameRequestDTO struct {
	TelegramID  int64  `json:"telegram_id"`
	NewUsername string `json:"new_username"`
}

type BlockRequestDTO struct {
	TelegramID int64 `json:"telegram_id"`
	Blocked    bool  `json:"blocked"`
}

type DeleteUserRequestDTO struct {
	TelegramID int64 `json:"telegram_id"`
}
