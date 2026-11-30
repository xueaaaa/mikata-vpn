package plan_payment_method

import (
	"context"
	"errors"
	"io"
	"reflect"
	"testing"
	"time"
	"uuid"

	"github.com/shopspring/decimal"
	domain "github.com/xueaaaa/mikata-vpn/internal/errors"
	repository "github.com/xueaaaa/mikata-vpn/internal/repository/plan_payment_method"
)

var (
	planID          = uuid.MustParse("11111111-1111-4111-8111-111111111111")
	missingID       = uuid.MustParse("22222222-2222-4222-8222-222222222222")
	internalID      = uuid.MustParse("33333333-3333-4333-8333-333333333333")
	inactiveID      = uuid.MustParse("44444444-4444-4444-8444-444444444444")
	paymentMethodID = uuid.MustParse("55555555-5555-4555-8555-555555555555")
)

type planPaymentMethodRepositoryMock struct {
	called          bool
	id              uuid.UUID
	planID          uuid.UUID
	paymentMethodID uuid.UUID
	price           decimal.Decimal
	currency        string
	boolCalled      bool
	boolValue       bool
	err             error
	empty           bool
}

func (s *planPaymentMethodRepositoryMock) Create(_ context.Context, id uuid.UUID, methodID uuid.UUID, price decimal.Decimal, currency string, active bool) (uuid.UUID, error) {
	s.called, s.planID, s.paymentMethodID, s.price, s.currency, s.boolValue = true, id, methodID, price, currency, active
	if s.err != nil {
		return uuid.Nil(), s.err
	}
	return uuid.Max(), nil
}

func (s *planPaymentMethodRepositoryMock) Get(_ context.Context, id uuid.UUID) (repository.PlanPaymentMethod, error) {
	s.called, s.id = true, id
	if s.err != nil {
		return repository.PlanPaymentMethod{}, s.err
	}
	return repository.PlanPaymentMethod{
		ID: id, PlanID: planID, PaymentMethodID: paymentMethodID, Price: decimal.RequireFromString("123.456789"), Currency: "RUB", IsActive: id != inactiveID,
		CreatedAt: time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC),
	}, nil
}

func (s *planPaymentMethodRepositoryMock) GetForPlan(ctx context.Context, id uuid.UUID) ([]repository.PlanPaymentMethod, error) {
	s.called, s.planID = true, id
	if s.err != nil {
		return nil, s.err
	}
	if s.empty {
		return []repository.PlanPaymentMethod{}, nil
	}
	first, _ := s.Get(ctx, uuid.Max())
	second, _ := s.Get(ctx, inactiveID)
	return []repository.PlanPaymentMethod{first, second}, nil
}

func (s *planPaymentMethodRepositoryMock) ChangePrice(_ context.Context, id uuid.UUID, price decimal.Decimal) error {
	s.called, s.id, s.price = true, id, price
	return s.err
}

func (s *planPaymentMethodRepositoryMock) ChangeCurrency(_ context.Context, id uuid.UUID, currency string) error {
	s.called, s.id, s.currency = true, id, currency
	return s.err
}

func (s *planPaymentMethodRepositoryMock) ChangeActive(_ context.Context, id uuid.UUID, active bool) error {
	s.called, s.id, s.boolCalled, s.boolValue = true, id, true, active
	return s.err
}

func (s *planPaymentMethodRepositoryMock) Delete(_ context.Context, id uuid.UUID) error {
	s.called, s.id = true, id
	return s.err
}

func TestPlanPaymentMethodService_Create(t *testing.T) {
	for _, active := range []bool{true, false} {
		mock := &planPaymentMethodRepositoryMock{}
		service := NewService(mock)
		price := decimal.RequireFromString("123.456789")
		id, err := service.Create(context.Background(), planID, paymentMethodID, price, "RUB", active)
		if err != nil {
			t.Fatal(err)
		}
		if id != uuid.Max() {
			t.Errorf("unexpected ID: %v", id)
		}
		if !mock.called || mock.planID != planID || mock.paymentMethodID != paymentMethodID || !mock.price.Equal(price) || mock.currency != "RUB" || mock.boolValue != active {
			t.Errorf("unexpected create arguments: %+v", mock)
		}
	}
}

func TestPlanPaymentMethodService_Get(t *testing.T) {
	for _, id := range []uuid.UUID{uuid.Max(), inactiveID} {
		mock := &planPaymentMethodRepositoryMock{}
		service := NewService(mock)
		got, err := service.Get(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		want, _ := mock.Get(context.Background(), id)
		if !reflect.DeepEqual(got, PlanPaymentMethod(want)) {
			t.Errorf("unexpected plan payment method: %+v", got)
		}
		if mock.id != id {
			t.Errorf("unexpected get ID: %v", mock.id)
		}
	}
}

func TestPlanPaymentMethodService_GetForPlan(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{}
	service := NewService(mock)
	got, err := service.GetForPlan(context.Background(), planID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 methods, got %d", len(got))
	}
	want, _ := mock.GetForPlan(context.Background(), planID)
	for i, m := range want {
		if !reflect.DeepEqual(got[i], PlanPaymentMethod(m)) {
			t.Errorf("unexpected method at %d: %+v", i, got[i])
		}
	}
	if mock.planID != planID {
		t.Errorf("unexpected plan ID: %v", mock.planID)
	}
}

func TestPlanPaymentMethodService_GetForPlan_Empty(t *testing.T) {
	service := NewService(&planPaymentMethodRepositoryMock{empty: true})
	got, err := service.GetForPlan(context.Background(), planID)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || len(got) != 0 {
		t.Errorf("expected empty slice, got %+v", got)
	}
}

func TestPlanPaymentMethodService_InvalidPrice(t *testing.T) {
	for _, value := range []string{"0", "-1", "-0.000001"} {
		for _, operation := range []string{"Create", "ChangePrice"} {
			t.Run(operation+"/"+value, func(t *testing.T) {
				mock := &planPaymentMethodRepositoryMock{}
				service := NewService(mock)
				price := decimal.RequireFromString(value)
				var err error
				if operation == "Create" {
					id, createErr := service.Create(context.Background(), planID, paymentMethodID, price, "RUB", true)
					err = createErr
					if id != uuid.Nil() {
						t.Errorf("unexpected ID: %v", id)
					}
				} else {
					err = service.ChangePrice(context.Background(), uuid.Max(), price)
				}
				if !errors.Is(err, domain.ErrInvalidPrice) {
					t.Errorf("expected %v, got %v", domain.ErrInvalidPrice, err)
				}
				if mock.called {
					t.Error("repository called for invalid price")
				}
			})
		}
	}
}

func TestPlanPaymentMethodService_ChangePrice(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{}
	service := NewService(mock)
	err := service.ChangePrice(context.Background(), uuid.Max(), decimal.RequireFromString("0.000001"))
	if err != nil {
		t.Fatal(err)
	}
	if !mock.called || mock.id != uuid.Max() {
		t.Errorf("unexpected arguments: %+v", mock)
	}
	if !mock.price.Equal(decimal.RequireFromString("0.000001")) {
		t.Errorf("unexpected price: %v", mock.price)
	}
}

func TestPlanPaymentMethodService_ChangeCurrency(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{}
	service := NewService(mock)
	err := service.ChangeCurrency(context.Background(), uuid.Max(), "USD")
	if err != nil {
		t.Fatal(err)
	}
	if !mock.called || mock.id != uuid.Max() {
		t.Errorf("unexpected arguments: %+v", mock)
	}
	if mock.currency != "USD" {
		t.Errorf("unexpected currency: %s", mock.currency)
	}
}

func TestPlanPaymentMethodService_ChangeActive(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{}
	service := NewService(mock)
	err := service.ChangeActive(context.Background(), uuid.Max(), false)
	if err != nil {
		t.Fatal(err)
	}
	if !mock.called || mock.id != uuid.Max() {
		t.Errorf("unexpected arguments: %+v", mock)
	}
	if !mock.boolCalled || mock.boolValue {
		t.Errorf("unexpected active: %+v", mock)
	}
}

func TestPlanPaymentMethodService_Delete(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{}
	service := NewService(mock)
	err := service.Delete(context.Background(), uuid.Max())
	if err != nil {
		t.Fatal(err)
	}
	if !mock.called || mock.id != uuid.Max() {
		t.Errorf("unexpected arguments: %+v", mock)
	}

}

func TestPlanPaymentMethodService_Create_PlanPaymentMethodAlreadyExists(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{err: domain.ErrPlanPaymentMethodAlreadyExists}
	service := NewService(mock)
	got, err := service.Create(context.Background(), planID, paymentMethodID, decimal.NewFromInt(100), "RUB", true)
	if !errors.Is(err, domain.ErrPlanPaymentMethodAlreadyExists) {
		t.Errorf("expected %v, got %v", domain.ErrPlanPaymentMethodAlreadyExists, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}
	if got != uuid.Nil() {
		t.Errorf("unexpected ID: %v", got)
	}
}

func TestPlanPaymentMethodService_Create_LinkingPlan(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{err: domain.ErrLinkingPlan}
	service := NewService(mock)
	got, err := service.Create(context.Background(), planID, paymentMethodID, decimal.NewFromInt(100), "RUB", true)
	if !errors.Is(err, domain.ErrLinkingPlan) {
		t.Errorf("expected %v, got %v", domain.ErrLinkingPlan, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}
	if got != uuid.Nil() {
		t.Errorf("unexpected ID: %v", got)
	}
}

func TestPlanPaymentMethodService_Create_LinkingPaymentMethod(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{err: domain.ErrLinkingPaymentMethod}
	service := NewService(mock)
	got, err := service.Create(context.Background(), planID, paymentMethodID, decimal.NewFromInt(100), "RUB", true)
	if !errors.Is(err, domain.ErrLinkingPaymentMethod) {
		t.Errorf("expected %v, got %v", domain.ErrLinkingPaymentMethod, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}
	if got != uuid.Nil() {
		t.Errorf("unexpected ID: %v", got)
	}
}

func TestPlanPaymentMethodService_Create_UnexpectedEOF(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{err: io.ErrUnexpectedEOF}
	service := NewService(mock)
	got, err := service.Create(context.Background(), planID, paymentMethodID, decimal.NewFromInt(100), "RUB", true)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}
	if got != uuid.Nil() {
		t.Errorf("unexpected ID: %v", got)
	}
}

func TestPlanPaymentMethodService_Get_PlanPaymentMethodNotFound(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{err: domain.ErrPlanPaymentMethodNotFound}
	service := NewService(mock)
	got, err := service.Get(context.Background(), missingID)
	if !errors.Is(err, domain.ErrPlanPaymentMethodNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPlanPaymentMethodNotFound, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}
	if !reflect.DeepEqual(got, PlanPaymentMethod{}) {
		t.Errorf("expected empty model, got %+v", got)
	}
}

func TestPlanPaymentMethodService_Get_UnexpectedEOF(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{err: io.ErrUnexpectedEOF}
	service := NewService(mock)
	got, err := service.Get(context.Background(), missingID)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}
	if !reflect.DeepEqual(got, PlanPaymentMethod{}) {
		t.Errorf("expected empty model, got %+v", got)
	}
}

func TestPlanPaymentMethodService_GetForPlan_UnexpectedEOF(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{err: io.ErrUnexpectedEOF}
	service := NewService(mock)
	got, err := service.GetForPlan(context.Background(), planID)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}
	if got != nil {
		t.Errorf("expected nil slice, got %+v", got)
	}
}

func TestPlanPaymentMethodService_ChangePrice_PlanPaymentMethodNotFound(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{err: domain.ErrPlanPaymentMethodNotFound}
	service := NewService(mock)
	err := service.ChangePrice(context.Background(), missingID, decimal.RequireFromString("0.000001"))
	if !errors.Is(err, domain.ErrPlanPaymentMethodNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPlanPaymentMethodNotFound, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}

}

func TestPlanPaymentMethodService_ChangePrice_UnexpectedEOF(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{err: io.ErrUnexpectedEOF}
	service := NewService(mock)
	err := service.ChangePrice(context.Background(), missingID, decimal.RequireFromString("0.000001"))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}

}

func TestPlanPaymentMethodService_ChangeCurrency_PlanPaymentMethodNotFound(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{err: domain.ErrPlanPaymentMethodNotFound}
	service := NewService(mock)
	err := service.ChangeCurrency(context.Background(), missingID, "USD")
	if !errors.Is(err, domain.ErrPlanPaymentMethodNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPlanPaymentMethodNotFound, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}

}

func TestPlanPaymentMethodService_ChangeCurrency_UnexpectedEOF(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{err: io.ErrUnexpectedEOF}
	service := NewService(mock)
	err := service.ChangeCurrency(context.Background(), missingID, "USD")
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}

}

func TestPlanPaymentMethodService_ChangeActive_PlanPaymentMethodNotFound(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{err: domain.ErrPlanPaymentMethodNotFound}
	service := NewService(mock)
	err := service.ChangeActive(context.Background(), missingID, false)
	if !errors.Is(err, domain.ErrPlanPaymentMethodNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPlanPaymentMethodNotFound, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}

}

func TestPlanPaymentMethodService_ChangeActive_UnexpectedEOF(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{err: io.ErrUnexpectedEOF}
	service := NewService(mock)
	err := service.ChangeActive(context.Background(), missingID, false)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}

}

func TestPlanPaymentMethodService_Delete_PlanPaymentMethodNotFound(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{err: domain.ErrPlanPaymentMethodNotFound}
	service := NewService(mock)
	err := service.Delete(context.Background(), missingID)
	if !errors.Is(err, domain.ErrPlanPaymentMethodNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPlanPaymentMethodNotFound, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}

}

func TestPlanPaymentMethodService_Delete_UnexpectedEOF(t *testing.T) {
	mock := &planPaymentMethodRepositoryMock{err: io.ErrUnexpectedEOF}
	service := NewService(mock)
	err := service.Delete(context.Background(), missingID)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}

}
