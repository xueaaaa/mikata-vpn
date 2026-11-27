package user

import "uuid"

type CreateUserRequestDTO struct {
	TelegramID int64   `json:"telegram_id" validate:"required,gt=0"`
	Username   *string `json:"username" validate:"omitempty,min=5,max=32"`
}

type CreateUserResponseDTO struct {
	ID uuid.UUID `json:"id"`
}

type GetUserRequestDTO struct {
	TelegramID int64 `json:"telegram_id" validate:"required,gt=0"`
}

type ChangeUsernameRequestDTO struct {
	TelegramID  int64  `json:"telegram_id" validate:"required,gt=0"`
	NewUsername string `json:"new_username" validate:"required,min=5,max=32"`
}

type BlockRequestDTO struct {
	TelegramID int64 `json:"telegram_id" validate:"required,gt=0"`
	Blocked    bool  `json:"blocked" validate:"required,min=5,max=32"`
}

type DeleteUserRequestDTO struct {
	TelegramID int64 `json:"telegram_id" validate:"required,gt=0"`
}
