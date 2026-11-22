package user

import (
	"context"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/repository/user"
)

type UserService interface {
	Create(ctx context.Context, telegramID int64, username *string) (uuid.UUID, error)
}

type userService struct {
	repository user.UserRepository
}

func NewService(repository user.UserRepository) UserService {
	return &userService{
		repository: repository,
	}
}

func (s *userService) Create(ctx context.Context, telegramID int64, username *string) (uuid.UUID, error) {
	return s.repository.Create(ctx, telegramID, username)
}
