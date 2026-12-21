package payment_provider

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
	"uuid"

	domain "github.com/xueaaaa/mikata-vpn/internal/errors"
	repository "github.com/xueaaaa/mikata-vpn/internal/repository/payment_provider"
)

type paymentProviderRepositoryMock struct{}

func (r *paymentProviderRepositoryMock) Create(_ context.Context, code string, _ string, _ bool) (uuid.UUID, error) {
	if code == "exists" {
		return uuid.Nil(), domain.ErrPaymentProviderAlreadyExists
	}
	if code == "internal" {
		return uuid.Nil(), io.ErrUnexpectedEOF
	}
	return uuid.Max(), nil
}

func (r *paymentProviderRepositoryMock) GetByID(ctx context.Context, id uuid.UUID) (repository.PaymentProvider, error) {
	if id != uuid.Max() {
		return repository.PaymentProvider{}, domain.ErrPaymentProviderNotFound
	}
	return r.Get(ctx, "yookassa")
}

func (r *paymentProviderRepositoryMock) Get(_ context.Context, code string) (repository.PaymentProvider, error) {
	if code == "missing" {
		return repository.PaymentProvider{}, domain.ErrPaymentProviderNotFound
	}
	if code == "internal" {
		return repository.PaymentProvider{}, io.ErrUnexpectedEOF
	}
	return repository.PaymentProvider{
		ID: uuid.Max(), Code: code, Name: "YooKassa", IsActive: code != "inactive",
		CreatedAt: time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC),
	}, nil
}

func (r *paymentProviderRepositoryMock) ChangeName(_ context.Context, code string, _ string) error {
	if code == "missing" {
		return domain.ErrPaymentProviderNotFound
	}
	if code == "internal" {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func (r *paymentProviderRepositoryMock) ChangeActive(_ context.Context, code string, _ bool) error {
	if code == "missing" {
		return domain.ErrPaymentProviderNotFound
	}
	if code == "internal" {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func (r *paymentProviderRepositoryMock) Delete(_ context.Context, code string) error {
	if code == "missing" {
		return domain.ErrPaymentProviderNotFound
	}
	if code == "internal" {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func TestPaymentProviderService_Get(t *testing.T) {
	service := NewService(&paymentProviderRepositoryMock{})
	got, err := service.Get(context.Background(), "yookassa")
	if err != nil {
		t.Fatalf("get payment provider: %v", err)
	}
	if got.ID != uuid.Max() || got.Code != "yookassa" || got.Name != "YooKassa" || !got.IsActive {
		t.Errorf("unexpected payment provider: %+v", got)
	}
	if !got.CreatedAt.Equal(time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("unexpected created_at: %v", got.CreatedAt)
	}
	if !got.UpdatedAt.Equal(time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("unexpected updated_at: %v", got.UpdatedAt)
	}
}

func TestPaymentProviderService_Get_Inactive(t *testing.T) {
	service := NewService(&paymentProviderRepositoryMock{})
	got, err := service.Get(context.Background(), "inactive")
	if err != nil {
		t.Fatalf("get payment provider: %v", err)
	}
	if got.IsActive {
		t.Error("expected inactive payment provider")
	}
}

func TestPaymentProviderService_Get_PaymentProviderNotFound(t *testing.T) {
	service := NewService(&paymentProviderRepositoryMock{})
	got, err := service.Get(context.Background(), "missing")
	if !errors.Is(err, domain.ErrPaymentProviderNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPaymentProviderNotFound, err)
	}
	if got != (PaymentProvider{}) {
		t.Errorf("expected empty payment provider on failure, got %+v", got)
	}
}

func TestPaymentProviderService_Get_InternalError(t *testing.T) {
	service := NewService(&paymentProviderRepositoryMock{})
	got, err := service.Get(context.Background(), "internal")
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
	if got != (PaymentProvider{}) {
		t.Errorf("expected empty payment provider on failure, got %+v", got)
	}
}

func TestPaymentProviderService_Create(t *testing.T) {
	service := NewService(&paymentProviderRepositoryMock{})
	id, err := service.Create(context.Background(), "yookassa", "YooKassa", true)
	if !errors.Is(err, nil) {
		t.Errorf("expected %v, got %v", error(nil), err)
	}
	if id != uuid.Max() {
		t.Errorf("unexpected ID: %v", id)
	}
}

func TestPaymentProviderService_Create_PaymentProviderAlreadyExists(t *testing.T) {
	service := NewService(&paymentProviderRepositoryMock{})
	id, err := service.Create(context.Background(), "exists", "YooKassa", true)
	if !errors.Is(err, domain.ErrPaymentProviderAlreadyExists) {
		t.Errorf("expected %v, got %v", domain.ErrPaymentProviderAlreadyExists, err)
	}
	if id != uuid.Nil() {
		t.Errorf("unexpected ID: %v", id)
	}
}

func TestPaymentProviderService_Create_InternalError(t *testing.T) {
	service := NewService(&paymentProviderRepositoryMock{})
	id, err := service.Create(context.Background(), "internal", "YooKassa", true)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
	if id != uuid.Nil() {
		t.Errorf("unexpected ID: %v", id)
	}
}

func TestPaymentProviderService_ChangeName(t *testing.T) {
	service := NewService(&paymentProviderRepositoryMock{})
	err := service.ChangeName(context.Background(), "yookassa", "New name")
	if !errors.Is(err, nil) {
		t.Errorf("expected %v, got %v", error(nil), err)
	}

}

func TestPaymentProviderService_ChangeName_PaymentProviderNotFound(t *testing.T) {
	service := NewService(&paymentProviderRepositoryMock{})
	err := service.ChangeName(context.Background(), "missing", "New name")
	if !errors.Is(err, domain.ErrPaymentProviderNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPaymentProviderNotFound, err)
	}

}

func TestPaymentProviderService_ChangeName_InternalError(t *testing.T) {
	service := NewService(&paymentProviderRepositoryMock{})
	err := service.ChangeName(context.Background(), "internal", "New name")
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}

}

func TestPaymentProviderService_ChangeActive(t *testing.T) {
	service := NewService(&paymentProviderRepositoryMock{})
	err := service.ChangeActive(context.Background(), "yookassa", false)
	if !errors.Is(err, nil) {
		t.Errorf("expected %v, got %v", error(nil), err)
	}

}

func TestPaymentProviderService_ChangeActive_PaymentProviderNotFound(t *testing.T) {
	service := NewService(&paymentProviderRepositoryMock{})
	err := service.ChangeActive(context.Background(), "missing", false)
	if !errors.Is(err, domain.ErrPaymentProviderNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPaymentProviderNotFound, err)
	}

}

func TestPaymentProviderService_ChangeActive_InternalError(t *testing.T) {
	service := NewService(&paymentProviderRepositoryMock{})
	err := service.ChangeActive(context.Background(), "internal", false)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}

}

func TestPaymentProviderService_Delete(t *testing.T) {
	service := NewService(&paymentProviderRepositoryMock{})
	err := service.Delete(context.Background(), "yookassa")
	if !errors.Is(err, nil) {
		t.Errorf("expected %v, got %v", error(nil), err)
	}

}

func TestPaymentProviderService_Delete_PaymentProviderNotFound(t *testing.T) {
	service := NewService(&paymentProviderRepositoryMock{})
	err := service.Delete(context.Background(), "missing")
	if !errors.Is(err, domain.ErrPaymentProviderNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPaymentProviderNotFound, err)
	}

}

func TestPaymentProviderService_Delete_InternalError(t *testing.T) {
	service := NewService(&paymentProviderRepositoryMock{})
	err := service.Delete(context.Background(), "internal")
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}

}
