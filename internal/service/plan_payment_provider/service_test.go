package plan_payment_provider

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
	repository "github.com/xueaaaa/mikata-vpn/internal/repository/plan_payment_provider"
)

var (
	planID            = uuid.MustParse("11111111-1111-4111-8111-111111111111")
	missingID         = uuid.MustParse("22222222-2222-4222-8222-222222222222")
	internalID        = uuid.MustParse("33333333-3333-4333-8333-333333333333")
	inactiveID        = uuid.MustParse("44444444-4444-4444-8444-444444444444")
	paymentProviderID = uuid.MustParse("55555555-5555-4555-8555-555555555555")
)

type planPaymentProviderRepositoryMock struct {
	called            bool
	id                uuid.UUID
	planID            uuid.UUID
	paymentProviderID uuid.UUID
	price             decimal.Decimal
	currency          string
	boolCalled        bool
	boolValue         bool
	err               error
	empty             bool
}

func (s *planPaymentProviderRepositoryMock) Create(_ context.Context, id uuid.UUID, methodID uuid.UUID, price decimal.Decimal, currency string, active bool) (uuid.UUID, error) {
	s.called, s.planID, s.paymentProviderID, s.price, s.currency, s.boolValue = true, id, methodID, price, currency, active
	if s.err != nil {
		return uuid.Nil(), s.err
	}
	return uuid.Max(), nil
}

func (s *planPaymentProviderRepositoryMock) Get(_ context.Context, id uuid.UUID) (repository.PlanPaymentProvider, error) {
	s.called, s.id = true, id
	if s.err != nil {
		return repository.PlanPaymentProvider{}, s.err
	}
	return repository.PlanPaymentProvider{
		ID: id, PlanID: planID, PaymentProviderID: paymentProviderID, Price: decimal.RequireFromString("123.456789"), Currency: "RUB", IsActive: id != inactiveID,
		CreatedAt: time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC),
	}, nil
}

func (s *planPaymentProviderRepositoryMock) GetForPlan(ctx context.Context, id uuid.UUID) ([]repository.PlanPaymentProvider, error) {
	s.called, s.planID = true, id
	if s.err != nil {
		return nil, s.err
	}
	if s.empty {
		return []repository.PlanPaymentProvider{}, nil
	}
	first, _ := s.Get(ctx, uuid.Max())
	second, _ := s.Get(ctx, inactiveID)
	return []repository.PlanPaymentProvider{first, second}, nil
}

func (s *planPaymentProviderRepositoryMock) ChangePrice(_ context.Context, id uuid.UUID, price decimal.Decimal) error {
	s.called, s.id, s.price = true, id, price
	return s.err
}

func (s *planPaymentProviderRepositoryMock) ChangeCurrency(_ context.Context, id uuid.UUID, currency string) error {
	s.called, s.id, s.currency = true, id, currency
	return s.err
}

func (s *planPaymentProviderRepositoryMock) ChangeActive(_ context.Context, id uuid.UUID, active bool) error {
	s.called, s.id, s.boolCalled, s.boolValue = true, id, true, active
	return s.err
}

func (s *planPaymentProviderRepositoryMock) Delete(_ context.Context, id uuid.UUID) error {
	s.called, s.id = true, id
	return s.err
}

func TestPlanPaymentProviderService_Create(t *testing.T) {
	for _, active := range []bool{true, false} {
		mock := &planPaymentProviderRepositoryMock{}
		service := NewService(mock)
		price := decimal.RequireFromString("123.456789")
		id, err := service.Create(context.Background(), planID, paymentProviderID, price, "RUB", active)
		if err != nil {
			t.Fatal(err)
		}
		if id != uuid.Max() {
			t.Errorf("unexpected ID: %v", id)
		}
		if !mock.called || mock.planID != planID || mock.paymentProviderID != paymentProviderID || !mock.price.Equal(price) || mock.currency != "RUB" || mock.boolValue != active {
			t.Errorf("unexpected create arguments: %+v", mock)
		}
	}
}

func TestPlanPaymentProviderService_Get(t *testing.T) {
	for _, id := range []uuid.UUID{uuid.Max(), inactiveID} {
		mock := &planPaymentProviderRepositoryMock{}
		service := NewService(mock)
		got, err := service.Get(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		want, _ := mock.Get(context.Background(), id)
		if !reflect.DeepEqual(got, PlanPaymentProvider(want)) {
			t.Errorf("unexpected plan payment provider: %+v", got)
		}
		if mock.id != id {
			t.Errorf("unexpected get ID: %v", mock.id)
		}
	}
}

func TestPlanPaymentProviderService_GetForPlan(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{}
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
		if !reflect.DeepEqual(got[i], PlanPaymentProvider(m)) {
			t.Errorf("unexpected method at %d: %+v", i, got[i])
		}
	}
	if mock.planID != planID {
		t.Errorf("unexpected plan ID: %v", mock.planID)
	}
}

func TestPlanPaymentProviderService_GetForPlan_Empty(t *testing.T) {
	service := NewService(&planPaymentProviderRepositoryMock{empty: true})
	got, err := service.GetForPlan(context.Background(), planID)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || len(got) != 0 {
		t.Errorf("expected empty slice, got %+v", got)
	}
}

func TestPlanPaymentProviderService_InvalidPrice(t *testing.T) {
	for _, value := range []string{"0", "-1", "-0.000001"} {
		for _, operation := range []string{"Create", "ChangePrice"} {
			t.Run(operation+"/"+value, func(t *testing.T) {
				mock := &planPaymentProviderRepositoryMock{}
				service := NewService(mock)
				price := decimal.RequireFromString(value)
				var err error
				if operation == "Create" {
					id, createErr := service.Create(context.Background(), planID, paymentProviderID, price, "RUB", true)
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

func TestPlanPaymentProviderService_ChangePrice(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{}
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

func TestPlanPaymentProviderService_ChangeCurrency(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{}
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

func TestPlanPaymentProviderService_ChangeActive(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{}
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

func TestPlanPaymentProviderService_Delete(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{}
	service := NewService(mock)
	err := service.Delete(context.Background(), uuid.Max())
	if err != nil {
		t.Fatal(err)
	}
	if !mock.called || mock.id != uuid.Max() {
		t.Errorf("unexpected arguments: %+v", mock)
	}

}

func TestPlanPaymentProviderService_Create_PlanPaymentProviderAlreadyExists(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{err: domain.ErrPlanPaymentProviderAlreadyExists}
	service := NewService(mock)
	got, err := service.Create(context.Background(), planID, paymentProviderID, decimal.NewFromInt(100), "RUB", true)
	if !errors.Is(err, domain.ErrPlanPaymentProviderAlreadyExists) {
		t.Errorf("expected %v, got %v", domain.ErrPlanPaymentProviderAlreadyExists, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}
	if got != uuid.Nil() {
		t.Errorf("unexpected ID: %v", got)
	}
}

func TestPlanPaymentProviderService_Create_LinkingPlan(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{err: domain.ErrLinkingPlan}
	service := NewService(mock)
	got, err := service.Create(context.Background(), planID, paymentProviderID, decimal.NewFromInt(100), "RUB", true)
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

func TestPlanPaymentProviderService_Create_LinkingPaymentProvider(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{err: domain.ErrLinkingPaymentProvider}
	service := NewService(mock)
	got, err := service.Create(context.Background(), planID, paymentProviderID, decimal.NewFromInt(100), "RUB", true)
	if !errors.Is(err, domain.ErrLinkingPaymentProvider) {
		t.Errorf("expected %v, got %v", domain.ErrLinkingPaymentProvider, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}
	if got != uuid.Nil() {
		t.Errorf("unexpected ID: %v", got)
	}
}

func TestPlanPaymentProviderService_Create_UnexpectedEOF(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{err: io.ErrUnexpectedEOF}
	service := NewService(mock)
	got, err := service.Create(context.Background(), planID, paymentProviderID, decimal.NewFromInt(100), "RUB", true)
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

func TestPlanPaymentProviderService_Get_PlanPaymentProviderNotFound(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{err: domain.ErrPlanPaymentProviderNotFound}
	service := NewService(mock)
	got, err := service.Get(context.Background(), missingID)
	if !errors.Is(err, domain.ErrPlanPaymentProviderNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPlanPaymentProviderNotFound, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}
	if !reflect.DeepEqual(got, PlanPaymentProvider{}) {
		t.Errorf("expected empty model, got %+v", got)
	}
}

func TestPlanPaymentProviderService_Get_UnexpectedEOF(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{err: io.ErrUnexpectedEOF}
	service := NewService(mock)
	got, err := service.Get(context.Background(), missingID)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}
	if !reflect.DeepEqual(got, PlanPaymentProvider{}) {
		t.Errorf("expected empty model, got %+v", got)
	}
}

func TestPlanPaymentProviderService_GetForPlan_UnexpectedEOF(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{err: io.ErrUnexpectedEOF}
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

func TestPlanPaymentProviderService_ChangePrice_PlanPaymentProviderNotFound(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{err: domain.ErrPlanPaymentProviderNotFound}
	service := NewService(mock)
	err := service.ChangePrice(context.Background(), missingID, decimal.RequireFromString("0.000001"))
	if !errors.Is(err, domain.ErrPlanPaymentProviderNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPlanPaymentProviderNotFound, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}

}

func TestPlanPaymentProviderService_ChangePrice_UnexpectedEOF(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{err: io.ErrUnexpectedEOF}
	service := NewService(mock)
	err := service.ChangePrice(context.Background(), missingID, decimal.RequireFromString("0.000001"))
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}

}

func TestPlanPaymentProviderService_ChangeCurrency_PlanPaymentProviderNotFound(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{err: domain.ErrPlanPaymentProviderNotFound}
	service := NewService(mock)
	err := service.ChangeCurrency(context.Background(), missingID, "USD")
	if !errors.Is(err, domain.ErrPlanPaymentProviderNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPlanPaymentProviderNotFound, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}

}

func TestPlanPaymentProviderService_ChangeCurrency_UnexpectedEOF(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{err: io.ErrUnexpectedEOF}
	service := NewService(mock)
	err := service.ChangeCurrency(context.Background(), missingID, "USD")
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}

}

func TestPlanPaymentProviderService_ChangeActive_PlanPaymentProviderNotFound(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{err: domain.ErrPlanPaymentProviderNotFound}
	service := NewService(mock)
	err := service.ChangeActive(context.Background(), missingID, false)
	if !errors.Is(err, domain.ErrPlanPaymentProviderNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPlanPaymentProviderNotFound, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}

}

func TestPlanPaymentProviderService_ChangeActive_UnexpectedEOF(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{err: io.ErrUnexpectedEOF}
	service := NewService(mock)
	err := service.ChangeActive(context.Background(), missingID, false)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}

}

func TestPlanPaymentProviderService_Delete_PlanPaymentProviderNotFound(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{err: domain.ErrPlanPaymentProviderNotFound}
	service := NewService(mock)
	err := service.Delete(context.Background(), missingID)
	if !errors.Is(err, domain.ErrPlanPaymentProviderNotFound) {
		t.Errorf("expected %v, got %v", domain.ErrPlanPaymentProviderNotFound, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}

}

func TestPlanPaymentProviderService_Delete_UnexpectedEOF(t *testing.T) {
	mock := &planPaymentProviderRepositoryMock{err: io.ErrUnexpectedEOF}
	service := NewService(mock)
	err := service.Delete(context.Background(), missingID)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("expected %v, got %v", io.ErrUnexpectedEOF, err)
	}
	if !mock.called {
		t.Error("repository was not called")
	}

}
