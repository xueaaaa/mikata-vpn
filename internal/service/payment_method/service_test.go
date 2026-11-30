package payment_method

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"
	"uuid"

	domain "github.com/xueaaaa/mikata-vpn/internal/errors"
	repository "github.com/xueaaaa/mikata-vpn/internal/repository/payment_method"
)

var (
	providerID = uuid.MustParse("11111111-1111-4111-8111-111111111111")
	missingID  = uuid.MustParse("22222222-2222-4222-8222-222222222222")
	internalID = uuid.MustParse("33333333-3333-4333-8333-333333333333")
	inactiveID = uuid.MustParse("44444444-4444-4444-8444-444444444444")
)

type paymentMethodRepositoryMock struct {
	called     bool
	id         uuid.UUID
	providerID uuid.UUID
	code       string
	name       string
	boolCalled bool
	boolValue  bool
}

func (s *paymentMethodRepositoryMock) Create(_ context.Context, id uuid.UUID, code string, name string, active bool) (uuid.UUID, error) {
	s.called, s.providerID, s.code, s.name, s.boolValue = true, id, code, name, active
	if code == "exists" {
		return uuid.Nil(), domain.ErrPaymentMethodAlreadyExists
	}
	if code == "linking" {
		return uuid.Nil(), domain.ErrLinkingPaymentProvider
	}
	if code == "internal" {
		return uuid.Nil(), io.ErrUnexpectedEOF
	}
	return uuid.Max(), nil
}

func (s *paymentMethodRepositoryMock) Get(_ context.Context, id uuid.UUID) (repository.PaymentMethod, error) {
	s.called, s.id = true, id
	if id == missingID {
		return repository.PaymentMethod{}, domain.ErrPaymentMethodNotFound
	}
	if id == internalID {
		return repository.PaymentMethod{}, io.ErrUnexpectedEOF
	}
	return repository.PaymentMethod{
		ID: id, ProviderID: providerID, Code: "bank_card", Name: "Bank card", IsActive: id != inactiveID,
		CreatedAt: time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC),
	}, nil
}

func (s *paymentMethodRepositoryMock) ChangeName(_ context.Context, id uuid.UUID, name string) error {
	s.called, s.id, s.name = true, id, name
	if id == missingID {
		return domain.ErrPaymentMethodNotFound
	}
	if id == internalID {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func (s *paymentMethodRepositoryMock) ChangeActive(_ context.Context, id uuid.UUID, active bool) error {
	s.called, s.id, s.boolCalled, s.boolValue = true, id, true, active
	if id == missingID {
		return domain.ErrPaymentMethodNotFound
	}
	if id == internalID {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func (s *paymentMethodRepositoryMock) Delete(_ context.Context, id uuid.UUID) error {
	s.called, s.id = true, id
	if id == missingID {
		return domain.ErrPaymentMethodNotFound
	}
	if id == internalID {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func TestPaymentMethodService_Get(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	got, err := service.Get(context.Background(), uuid.Max())
	if err != nil {
		t.Fatalf("get payment method: %v", err)
	}
	if got.ID != uuid.Max() || got.ProviderID != providerID || got.Code != "bank_card" || got.Name != "Bank card" || !got.IsActive {
		t.Errorf("unexpected payment method: %+v", got)
	}
	if !got.CreatedAt.Equal(time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("unexpected created_at: %v", got.CreatedAt)
	}
	if !got.UpdatedAt.Equal(time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("unexpected updated_at: %v", got.UpdatedAt)
	}
}

func TestPaymentMethodService_Get_Inactive(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	got, err := service.Get(context.Background(), inactiveID)
	if err != nil {
		t.Fatalf("get payment method: %v", err)
	}
	if got.IsActive {
		t.Error("expected inactive payment method")
	}
}

func TestPaymentMethodService_Get_PaymentMethodNotFound(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	got, err := service.Get(context.Background(), missingID)
	if !errors.Is(err, domain.ErrPaymentMethodNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPaymentMethodNotFound, err)
	}
	if got != (PaymentMethod{}) {
		t.Errorf("expected empty payment method on failure, got %+v", got)
	}
}

func TestPaymentMethodService_Get_InternalError(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	got, err := service.Get(context.Background(), internalID)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
	if got != (PaymentMethod{}) {
		t.Errorf("expected empty payment method on failure, got %+v", got)
	}
}

func TestPaymentMethodService_Create(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	id, err := service.Create(context.Background(), providerID, "bank_card", "Bank card", true)
	if !errors.Is(err, nil) {
		t.Errorf("expected %v, got %v", error(nil), err)
	}
	if id != uuid.Max() {
		t.Errorf("unexpected ID: %v", id)
	}
}

func TestPaymentMethodService_Create_PaymentMethodAlreadyExists(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	id, err := service.Create(context.Background(), providerID, "exists", "Bank card", true)
	if !errors.Is(err, domain.ErrPaymentMethodAlreadyExists) {
		t.Errorf("expected %v, got %v", domain.ErrPaymentMethodAlreadyExists, err)
	}
	if id != uuid.Nil() {
		t.Errorf("unexpected ID: %v", id)
	}
}

func TestPaymentMethodService_Create_InternalError(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	id, err := service.Create(context.Background(), providerID, "internal", "Bank card", true)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
	if id != uuid.Nil() {
		t.Errorf("unexpected ID: %v", id)
	}
}

func TestPaymentMethodService_ChangeName(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	err := service.ChangeName(context.Background(), uuid.Max(), "New name")
	if !errors.Is(err, nil) {
		t.Errorf("expected %v, got %v", error(nil), err)
	}
}

func TestPaymentMethodService_ChangeName_PaymentMethodNotFound(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	err := service.ChangeName(context.Background(), missingID, "New name")
	if !errors.Is(err, domain.ErrPaymentMethodNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPaymentMethodNotFound, err)
	}
}

func TestPaymentMethodService_ChangeName_InternalError(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	err := service.ChangeName(context.Background(), internalID, "New name")
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
}

func TestPaymentMethodService_ChangeActive(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	err := service.ChangeActive(context.Background(), uuid.Max(), false)
	if !errors.Is(err, nil) {
		t.Errorf("expected %v, got %v", error(nil), err)
	}
}

func TestPaymentMethodService_ChangeActive_PaymentMethodNotFound(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	err := service.ChangeActive(context.Background(), missingID, false)
	if !errors.Is(err, domain.ErrPaymentMethodNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPaymentMethodNotFound, err)
	}
}

func TestPaymentMethodService_ChangeActive_InternalError(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	err := service.ChangeActive(context.Background(), internalID, false)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
}

func TestPaymentMethodService_Delete(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	err := service.Delete(context.Background(), uuid.Max())
	if !errors.Is(err, nil) {
		t.Errorf("expected %v, got %v", error(nil), err)
	}
}

func TestPaymentMethodService_Delete_PaymentMethodNotFound(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	err := service.Delete(context.Background(), missingID)
	if !errors.Is(err, domain.ErrPaymentMethodNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPaymentMethodNotFound, err)
	}
}

func TestPaymentMethodService_Delete_InternalError(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	err := service.Delete(context.Background(), internalID)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
}

func TestPaymentMethodService_Create_LinkingPaymentMethod(t *testing.T) {
	service := NewService(&paymentMethodRepositoryMock{})
	id, err := service.Create(context.Background(), providerID, "linking", "Bank card", true)
	if !errors.Is(err, domain.ErrLinkingPaymentProvider) {
		t.Errorf("expected %v, got %v", domain.ErrLinkingPaymentProvider, err)
	}
	if id != uuid.Nil() {
		t.Errorf("unexpected ID: %v", id)
	}
}

func TestPaymentMethodService_Arguments(t *testing.T) {
	mock := &paymentMethodRepositoryMock{}
	service := NewService(mock)
	ctx := context.Background()
	for _, active := range []bool{true, false} {
		if _, err := service.Create(ctx, providerID, "bank_card", "Bank card", active); err != nil {
			t.Fatal(err)
		}
		if !mock.called || mock.providerID != providerID || mock.code != "bank_card" || mock.name != "Bank card" || mock.boolValue != active {
			t.Errorf("unexpected create arguments: %+v", mock)
		}
	}
	if _, err := service.Get(ctx, uuid.Max()); err != nil {
		t.Fatal(err)
	}
	if mock.id != uuid.Max() {
		t.Errorf("unexpected get ID: %v", mock.id)
	}
	mock.id, mock.name = uuid.Nil(), ""
	if err := service.ChangeName(ctx, uuid.Max(), "New name"); err != nil {
		t.Fatal(err)
	}
	if mock.id != uuid.Max() || mock.name != "New name" {
		t.Errorf("unexpected change name arguments: %+v", mock)
	}
	for _, active := range []bool{true, false} {
		mock.id, mock.boolCalled = uuid.Nil(), false
		if err := service.ChangeActive(ctx, uuid.Max(), active); err != nil {
			t.Fatal(err)
		}
		if !mock.boolCalled || mock.id != uuid.Max() || mock.boolValue != active {
			t.Errorf("unexpected change active arguments: %+v", mock)
		}
	}
	mock.id = uuid.Nil()
	if err := service.Delete(ctx, uuid.Max()); err != nil {
		t.Fatal(err)
	}
	if mock.id != uuid.Max() {
		t.Errorf("unexpected delete ID: %v", mock.id)
	}
}
