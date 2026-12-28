package user

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
	"uuid"

	domain "github.com/xueaaaa/mikata-vpn/internal/errors"
	repository "github.com/xueaaaa/mikata-vpn/internal/repository/user"
)

type userRepositoryMock struct{}

func (r *userRepositoryMock) Create(_ context.Context, _ int64, _ *string) (uuid.UUID, error) {
	return uuid.Max(), nil
}

func (r *userRepositoryMock) CreateAdmin(_ context.Context, _ int64, _ *string) (uuid.UUID, error) {
	return uuid.Max(), nil
}

func (r *userRepositoryMock) Get(_ context.Context, telegramID int64) (repository.User, error) {
	if telegramID == 67 {
		return repository.User{}, domain.ErrUserNotFound
	}
	if telegramID == 68 {
		return repository.User{}, io.ErrUnexpectedEOF
	}
	var username *string
	if telegramID != 11 {
		name := "alice"
		username = &name
	}
	return repository.User{
		ID: uuid.Max(), TelegramID: telegramID, Username: username,
		AccessLevel: 1, Blocked: true,
		CreatedAt: time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC),
	}, nil
}

func (r *userRepositoryMock) ChangeUsername(_ context.Context, _ int64, _ string) error {
	return nil
}

func (r *userRepositoryMock) Block(_ context.Context, _ int64, _ bool) error {
	return nil
}

func (r *userRepositoryMock) Delete(_ context.Context, _ int64) error {
	return nil
}

func TestUserService_Get(t *testing.T) {
	service := NewService(&userRepositoryMock{}, nil)
	got, err := service.Get(context.Background(), 10)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	expectedTime := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	if got.ID != uuid.Max() || got.TelegramID != 10 || got.AccessLevel != Admin ||
		!got.Blocked || !got.CreatedAt.Equal(expectedTime) {
		t.Errorf("unexpected user: %+v", got)
	}
	if got.Username == nil || *got.Username != "alice" {
		t.Errorf("expected username alice, got %v", got.Username)
	}
}

func TestUserService_Get_WithoutUsername(t *testing.T) {
	service := NewService(&userRepositoryMock{}, nil)
	got, err := service.Get(context.Background(), 11)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if got.Username != nil {
		t.Errorf("expected nil username, got %v", got.Username)
	}
}

func TestUserService_Get_UserNotFound(t *testing.T) {
	service := NewService(&userRepositoryMock{}, nil)
	got, err := service.Get(context.Background(), 67)
	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Errorf("expected user not found, got %v", err)
	}
	if got != (User{}) {
		t.Errorf("expected empty user on failure, got %+v", got)
	}
}

func TestUserService_Get_InternalError(t *testing.T) {
	service := NewService(&userRepositoryMock{}, nil)
	got, err := service.Get(context.Background(), 68)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected repository error, got %v", err)
	}
	if got != (User{}) {
		t.Errorf("expected empty user on failure, got %+v", got)
	}
}
