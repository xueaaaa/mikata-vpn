package user

import (
	"context"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/repository/user"
)

type UserService interface {
	Create(ctx context.Context, telegramID int64, username *string) (uuid.UUID, error)
	Get(ctx context.Context, telegramID int64) (User, error)
	ChangeUsername(ctx context.Context, telegramId int64, newUsername string) error
	Block(ctx context.Context, telegramId int64, blocked bool) error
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

func (s *userService) Get(ctx context.Context, telegramID int64) (User, error) {
	dbModel, err := s.repository.Get(ctx, telegramID)
	if err != nil {
		return User{}, err
	}

	return User{
		ID:          dbModel.ID,
		TelegramID:  dbModel.TelegramID,
		Username:    dbModel.Username,
		AccessLevel: AccessLevel(dbModel.AccessLevel),
		Blocked:     dbModel.Blocked,
		CreatedAt:   dbModel.CreatedAt,
	}, err
}

func (s *userService) ChangeUsername(ctx context.Context, telegramId int64, newUsername string) error {
	return s.repository.ChangeUsername(ctx, telegramId, newUsername)
}

func (s *userService) Block(ctx context.Context, telegramId int64, blocked bool) error {
	return s.repository.Block(ctx, telegramId, blocked)
}
