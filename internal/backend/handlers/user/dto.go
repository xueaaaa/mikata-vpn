package user

import "uuid"

type CreateUserRequestDTO struct {
	TelegramID int64   `json:"telegram_id" validate:"required,gt=0"`
	Username   *string `json:"username" validate:"omitempty,max=32"`
}

type CreateUserResponseDTO struct {
	ID uuid.UUID `json:"id"`
}

type GetUserRequestDTO struct {
	TelegramID int64 `json:"telegram_id" validate:"required,gt=0"`
}

type UsedTrialResponseDTO struct {
	TelegramID int64 `json:"telegram_id"`
	Used       bool  `json:"used"`
}

type ChangeUsernameRequestDTO struct {
	TelegramID  int64  `json:"telegram_id" validate:"required,gt=0"`
	NewUsername string `json:"new_username" validate:"required,max=32"`
}

type BlockRequestDTO struct {
	TelegramID int64 `json:"telegram_id" validate:"required,gt=0"`
	Blocked    *bool `json:"blocked" validate:"required"`
}

type DeleteUserRequestDTO struct {
	TelegramID int64 `json:"telegram_id" validate:"required,gt=0"`
}
