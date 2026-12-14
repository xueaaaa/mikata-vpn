package user

import (
	"context"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/remnawave"
	"github.com/xueaaaa/mikata-vpn/internal/repository/order"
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
	userRepository  user.UserRepository
	orderRepository order.OrderRepository
	remnawaveClient *remnawave.Client
}

func NewService(
	userRepository user.UserRepository,
	orderRepository order.OrderRepository,
	remnawaveClient *remnawave.Client,
) UserService {
	return &userService{
		userRepository:  userRepository,
		orderRepository: orderRepository,
		remnawaveClient: remnawaveClient,
	}
}

func (s *userService) Create(ctx context.Context, telegramID int64, username *string) (uuid.UUID, error) {
	return s.userRepository.Create(ctx, telegramID, username)
}

func (s *userService) CreateAdmin(ctx context.Context, telegramID int64, username *string) (uuid.UUID, error) {
	return s.userRepository.CreateAdmin(ctx, telegramID, username)
}

func (s *userService) Get(ctx context.Context, telegramID int64) (User, error) {
	dbModel, err := s.userRepository.Get(ctx, telegramID)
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
	return s.userRepository.ChangeUsername(ctx, telegramID, newUsername)
}

func (s *userService) Block(ctx context.Context, telegramID int64, blocked bool) error {
	err := s.userRepository.Block(ctx, telegramID, blocked)
	if err != nil {
		return err
	}

	u, err := s.Get(ctx, telegramID)
	if err != nil {
		return err
	}

	orders, err := s.orderRepository.GetForUser(ctx, u.ID)
	if err != nil {
		return err
	}

	for _, o := range orders {
		if o.RemnawaveID != nil {
			if blocked {
				err = s.remnawaveClient.DisableUser(*o.RemnawaveID)
				if err != nil {
					return err
				}
			} else {
				err = s.remnawaveClient.EnableUser(*o.RemnawaveID)
				if err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func (s *userService) Delete(ctx context.Context, telegramID int64) error {
	return s.userRepository.Delete(ctx, telegramID)
}
