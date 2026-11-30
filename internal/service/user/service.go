package user

import (
	"context"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/repository/user"
)

type UserService interface {
	Create(ctx context.Context, telegramID int64, username *string) (uuid.UUID, error)
	CreateAdmin(ctx context.Context, telegramID int64, username *string) (uuid.UUID, error)
	Get(ctx context.Context, telegramID int64) (User, error)
	ChangeUsername(ctx context.Context, telegramID int64, newUsername string) error
	Block(ctx context.Context, telegramID int64, blocked bool) error
	Delete(ctx context.Context, telegramID int64) error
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

func (s *userService) CreateAdmin(ctx context.Context, telegramID int64, username *string) (uuid.UUID, error) {
	return s.repository.CreateAdmin(ctx, telegramID, username)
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

func (s *userService) ChangeUsername(ctx context.Context, telegramID int64, newUsername string) error {
	return s.repository.ChangeUsername(ctx, telegramID, newUsername)
}

func (s *userService) Block(ctx context.Context, telegramID int64, blocked bool) error {
	return s.repository.Block(ctx, telegramID, blocked)
}

func (s *userService) Delete(ctx context.Context, telegramID int64) error {
	return s.repository.Delete(ctx, telegramID)
}
