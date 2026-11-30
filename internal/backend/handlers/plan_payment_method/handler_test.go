package plan_payment_method

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/service/plan_payment_method"
)

var (
	planID          = uuid.MustParse("11111111-1111-4111-8111-111111111111")
	missingID       = uuid.MustParse("22222222-2222-4222-8222-222222222222")
	internalID      = uuid.MustParse("33333333-3333-4333-8333-333333333333")
	inactiveID      = uuid.MustParse("44444444-4444-4444-8444-444444444444")
	paymentMethodID = uuid.MustParse("55555555-5555-4555-8555-555555555555")
)

type planPaymentMethodServiceMock struct {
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

func (s *planPaymentMethodServiceMock) Create(_ context.Context, id uuid.UUID, methodID uuid.UUID, price decimal.Decimal, currency string, active bool) (uuid.UUID, error) {
	s.called, s.planID, s.paymentMethodID, s.price, s.currency, s.boolValue = true, id, methodID, price, currency, active
	if s.err != nil {
		return uuid.Nil(), s.err
	}
	return uuid.Max(), nil
}

func (s *planPaymentMethodServiceMock) Get(_ context.Context, id uuid.UUID) (plan_payment_method.PlanPaymentMethod, error) {
	s.called, s.id = true, id
	if s.err != nil {
		return plan_payment_method.PlanPaymentMethod{}, s.err
	}
	return plan_payment_method.PlanPaymentMethod{
		ID: id, PlanID: planID, PaymentMethodID: paymentMethodID, Price: decimal.RequireFromString("123.456789"), Currency: "RUB", IsActive: id != inactiveID,
		CreatedAt: time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC),
	}, nil
}

func (s *planPaymentMethodServiceMock) GetForPlan(ctx context.Context, id uuid.UUID) ([]plan_payment_method.PlanPaymentMethod, error) {
	s.called, s.planID = true, id
	if s.err != nil {
		return nil, s.err
	}
	if s.empty {
		return []plan_payment_method.PlanPaymentMethod{}, nil
	}
	first, _ := s.Get(ctx, uuid.Max())
	second, _ := s.Get(ctx, inactiveID)
	return []plan_payment_method.PlanPaymentMethod{first, second}, nil
}

func (s *planPaymentMethodServiceMock) ChangePrice(_ context.Context, id uuid.UUID, price decimal.Decimal) error {
	s.called, s.id, s.price = true, id, price
	return s.err
}

func (s *planPaymentMethodServiceMock) ChangeCurrency(_ context.Context, id uuid.UUID, currency string) error {
	s.called, s.id, s.currency = true, id, currency
	return s.err
}

func (s *planPaymentMethodServiceMock) ChangeActive(_ context.Context, id uuid.UUID, active bool) error {
	s.called, s.id, s.boolCalled, s.boolValue = true, id, true, active
	return s.err
}

func (s *planPaymentMethodServiceMock) Delete(_ context.Context, id uuid.UUID) error {
	s.called, s.id = true, id
	return s.err
}

func setupHandler(t *testing.T) (*planPaymentMethodServiceMock, PlanPaymentMethodHandler) {
	t.Helper()
	mock := &planPaymentMethodServiceMock{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := NewHandler(mock, validator.New(validator.WithRequiredStructEnabled()), logger)
	return mock, handler
}

func assertErrorResponse(t *testing.T, w *httptest.ResponseRecorder, status int, message string) {
	t.Helper()
	if w.Code != status {
		t.Errorf("expected %d status code, got %d", status, w.Code)
	}
	if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}
	var got errors.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}
	if message != "" && got.Message != message {
		t.Errorf("expected error %q, got %q", message, got.Message)
	}
	if got.Message == "" {
		t.Error("error message is missing")
	}
	if got.Timestamp.IsZero() {
		t.Error("error timestamp is missing")
	}
	if status == http.StatusInternalServerError && strings.Contains(w.Body.String(), io.ErrUnexpectedEOF.Error()) {
		t.Error("response exposes internal error")
	}
}

func TestPlanPaymentMethodHandler_Create(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"55555555-5555-4555-8555-555555555555","price":"123.456789","currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	if w.Code != 201 {
		t.Fatalf("unexpected status %d; body: %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("wrong Content-Type")
	}
	if !mock.called {
		t.Fatal("service was not called")
	}
	var got CreatePlanPaymentMethodResponseDTO
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != uuid.Max() || mock.planID != planID || mock.paymentMethodID != paymentMethodID || !mock.price.Equal(decimal.RequireFromString("123.456789")) || mock.currency != "RUB" || !mock.boolValue {
		t.Errorf("unexpected create result or arguments: %+v, %+v", got, mock)
	}
}

func TestPlanPaymentMethodHandler_Create_InvalidJSON(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, errors.ErrReadingRequest.Error())
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_InternalError(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = fmt.Errorf("operation: %w", io.ErrUnexpectedEOF)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"55555555-5555-4555-8555-555555555555","price":"123.456789","currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 500, errors.ErrInternalServerError.Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_MissingPlanID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"payment_method_id":"55555555-5555-4555-8555-555555555555","price":"123.456789","currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_NullPlanID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":null,"payment_method_id":"55555555-5555-4555-8555-555555555555","price":"123.456789","currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_NilPlanID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"00000000-0000-0000-0000-000000000000","payment_method_id":"55555555-5555-4555-8555-555555555555","price":"123.456789","currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_InvalidPlanID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"invalid-uuid","payment_method_id":"55555555-5555-4555-8555-555555555555","price":"123.456789","currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_MissingPaymentMethodID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","price":"123.456789","currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_NullPaymentMethodID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":null,"price":"123.456789","currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_NilPaymentMethodID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"00000000-0000-0000-0000-000000000000","price":"123.456789","currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_InvalidPaymentMethodID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"invalid-uuid","price":"123.456789","currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Get(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	if w.Code != 200 {
		t.Fatalf("unexpected status %d; body: %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("wrong Content-Type")
	}
	if !mock.called {
		t.Fatal("service was not called")
	}
	var got plan_payment_method.PlanPaymentMethod
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != uuid.Max() || got.PlanID != planID || got.PaymentMethodID != paymentMethodID || !got.Price.Equal(decimal.RequireFromString("123.456789")) || got.Currency != "RUB" || !got.IsActive || mock.id != uuid.Max() {
		t.Errorf("unexpected method: %+v", got)
	}
	if !got.CreatedAt.Equal(time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)) || !got.UpdatedAt.Equal(time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC)) {
		t.Errorf("unexpected timestamps: %+v", got)
	}
}

func TestPlanPaymentMethodHandler_Get_InvalidJSON(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, 400, errors.ErrReadingRequest.Error())
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Get_InternalError(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = fmt.Errorf("operation: %w", io.ErrUnexpectedEOF)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, 500, errors.ErrInternalServerError.Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Get_NotFound(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = fmt.Errorf("operation: %w", errors.ErrPlanPaymentMethodNotFound)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, 404, fmt.Errorf("operation: %w", errors.ErrPlanPaymentMethodNotFound).Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Get_MissingID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Get_NullID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":null}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Get_NilID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"00000000-0000-0000-0000-000000000000"}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Get_InvalidID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"invalid-uuid"}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_GetForPlan(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111"}`))
	w := httptest.NewRecorder()
	handler.GetForPlan(w, r)
	if w.Code != 200 {
		t.Fatalf("unexpected status %d; body: %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("wrong Content-Type")
	}
	if !mock.called {
		t.Fatal("service was not called")
	}
	var got []plan_payment_method.PlanPaymentMethod
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 methods, got %d", len(got))
	}
	if mock.planID != planID || got[0].ID != uuid.Max() || !got[0].IsActive || got[1].ID != inactiveID || got[1].IsActive || !got[0].Price.Equal(decimal.RequireFromString("123.456789")) {
		t.Errorf("unexpected methods: %+v", got)
	}
}

func TestPlanPaymentMethodHandler_GetForPlan_InvalidJSON(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{`))
	w := httptest.NewRecorder()
	handler.GetForPlan(w, r)
	assertErrorResponse(t, w, 400, errors.ErrReadingRequest.Error())
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_GetForPlan_InternalError(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = fmt.Errorf("operation: %w", io.ErrUnexpectedEOF)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111"}`))
	w := httptest.NewRecorder()
	handler.GetForPlan(w, r)
	assertErrorResponse(t, w, 500, errors.ErrInternalServerError.Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_GetForPlan_MissingPlanID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{}`))
	w := httptest.NewRecorder()
	handler.GetForPlan(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_GetForPlan_NullPlanID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":null}`))
	w := httptest.NewRecorder()
	handler.GetForPlan(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_GetForPlan_NilPlanID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"00000000-0000-0000-0000-000000000000"}`))
	w := httptest.NewRecorder()
	handler.GetForPlan(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_GetForPlan_InvalidPlanID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"invalid-uuid"}`))
	w := httptest.NewRecorder()
	handler.GetForPlan(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangePrice(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_price":"123.456789"}`))
	w := httptest.NewRecorder()
	handler.ChangePrice(w, r)
	if w.Code != 204 {
		t.Fatalf("unexpected status %d; body: %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("wrong Content-Type")
	}
	if !mock.called {
		t.Fatal("service was not called")
	}
	if mock.id != uuid.Max() {
		t.Errorf("unexpected ID: %v", mock.id)
	}
	if strings.TrimSpace(w.Body.String()) != "null" {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
	if !mock.price.Equal(decimal.RequireFromString("123.456789")) {
		t.Errorf("unexpected price: %v", mock.price)
	}
}

func TestPlanPaymentMethodHandler_ChangePrice_InvalidJSON(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{`))
	w := httptest.NewRecorder()
	handler.ChangePrice(w, r)
	assertErrorResponse(t, w, 400, errors.ErrReadingRequest.Error())
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangePrice_InternalError(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = fmt.Errorf("operation: %w", io.ErrUnexpectedEOF)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_price":"123.456789"}`))
	w := httptest.NewRecorder()
	handler.ChangePrice(w, r)
	assertErrorResponse(t, w, 500, errors.ErrInternalServerError.Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangePrice_NotFound(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = fmt.Errorf("operation: %w", errors.ErrPlanPaymentMethodNotFound)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_price":"123.456789"}`))
	w := httptest.NewRecorder()
	handler.ChangePrice(w, r)
	assertErrorResponse(t, w, 404, fmt.Errorf("operation: %w", errors.ErrPlanPaymentMethodNotFound).Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangePrice_MissingID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"new_price":"123.456789"}`))
	w := httptest.NewRecorder()
	handler.ChangePrice(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangePrice_NullID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":null,"new_price":"123.456789"}`))
	w := httptest.NewRecorder()
	handler.ChangePrice(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangePrice_NilID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"00000000-0000-0000-0000-000000000000","new_price":"123.456789"}`))
	w := httptest.NewRecorder()
	handler.ChangePrice(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangePrice_InvalidID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"invalid-uuid","new_price":"123.456789"}`))
	w := httptest.NewRecorder()
	handler.ChangePrice(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeCurrency(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_currency":"USD"}`))
	w := httptest.NewRecorder()
	handler.ChangeCurrency(w, r)
	if w.Code != 204 {
		t.Fatalf("unexpected status %d; body: %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("wrong Content-Type")
	}
	if !mock.called {
		t.Fatal("service was not called")
	}
	if mock.id != uuid.Max() {
		t.Errorf("unexpected ID: %v", mock.id)
	}
	if strings.TrimSpace(w.Body.String()) != "null" {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
	if mock.currency != "USD" {
		t.Errorf("unexpected currency: %s", mock.currency)
	}
}

func TestPlanPaymentMethodHandler_ChangeCurrency_InvalidJSON(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{`))
	w := httptest.NewRecorder()
	handler.ChangeCurrency(w, r)
	assertErrorResponse(t, w, 400, errors.ErrReadingRequest.Error())
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeCurrency_InternalError(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = fmt.Errorf("operation: %w", io.ErrUnexpectedEOF)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_currency":"USD"}`))
	w := httptest.NewRecorder()
	handler.ChangeCurrency(w, r)
	assertErrorResponse(t, w, 500, errors.ErrInternalServerError.Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeCurrency_NotFound(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = fmt.Errorf("operation: %w", errors.ErrPlanPaymentMethodNotFound)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_currency":"USD"}`))
	w := httptest.NewRecorder()
	handler.ChangeCurrency(w, r)
	assertErrorResponse(t, w, 404, fmt.Errorf("operation: %w", errors.ErrPlanPaymentMethodNotFound).Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeCurrency_MissingID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"new_currency":"USD"}`))
	w := httptest.NewRecorder()
	handler.ChangeCurrency(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeCurrency_NullID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":null,"new_currency":"USD"}`))
	w := httptest.NewRecorder()
	handler.ChangeCurrency(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeCurrency_NilID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"00000000-0000-0000-0000-000000000000","new_currency":"USD"}`))
	w := httptest.NewRecorder()
	handler.ChangeCurrency(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeCurrency_InvalidID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"invalid-uuid","new_currency":"USD"}`))
	w := httptest.NewRecorder()
	handler.ChangeCurrency(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeActive(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	if w.Code != 204 {
		t.Fatalf("unexpected status %d; body: %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("wrong Content-Type")
	}
	if !mock.called {
		t.Fatal("service was not called")
	}
	if mock.id != uuid.Max() {
		t.Errorf("unexpected ID: %v", mock.id)
	}
	if strings.TrimSpace(w.Body.String()) != "null" {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
	if !mock.boolCalled || !mock.boolValue {
		t.Error("unexpected active value")
	}
}

func TestPlanPaymentMethodHandler_ChangeActive_InvalidJSON(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, 400, errors.ErrReadingRequest.Error())
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeActive_InternalError(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = fmt.Errorf("operation: %w", io.ErrUnexpectedEOF)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, 500, errors.ErrInternalServerError.Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeActive_NotFound(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = fmt.Errorf("operation: %w", errors.ErrPlanPaymentMethodNotFound)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, 404, fmt.Errorf("operation: %w", errors.ErrPlanPaymentMethodNotFound).Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeActive_MissingID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeActive_NullID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":null,"is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeActive_NilID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"00000000-0000-0000-0000-000000000000","is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeActive_InvalidID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"invalid-uuid","is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Delete(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	if w.Code != 204 {
		t.Fatalf("unexpected status %d; body: %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("wrong Content-Type")
	}
	if !mock.called {
		t.Fatal("service was not called")
	}
	if mock.id != uuid.Max() {
		t.Errorf("unexpected ID: %v", mock.id)
	}
	if strings.TrimSpace(w.Body.String()) != "null" {
		t.Errorf("unexpected body: %s", w.Body.String())
	}

}

func TestPlanPaymentMethodHandler_Delete_InvalidJSON(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, 400, errors.ErrReadingRequest.Error())
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Delete_InternalError(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = fmt.Errorf("operation: %w", io.ErrUnexpectedEOF)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, 500, errors.ErrInternalServerError.Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Delete_NotFound(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = fmt.Errorf("operation: %w", errors.ErrPlanPaymentMethodNotFound)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, 404, fmt.Errorf("operation: %w", errors.ErrPlanPaymentMethodNotFound).Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Delete_MissingID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Delete_NullID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":null}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Delete_NilID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"00000000-0000-0000-0000-000000000000"}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Delete_InvalidID(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"invalid-uuid"}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_AlreadyExists(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = fmt.Errorf("create: %w", errors.ErrPlanPaymentMethodAlreadyExists)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"55555555-5555-4555-8555-555555555555","price":"123.456789","currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 409, "create: "+errors.ErrPlanPaymentMethodAlreadyExists.Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_LinkingPlan(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = fmt.Errorf("create: %w", errors.ErrLinkingPlan)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"55555555-5555-4555-8555-555555555555","price":"123.456789","currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 404, "create: "+errors.ErrLinkingPlan.Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_LinkingPaymentMethod(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = fmt.Errorf("create: %w", errors.ErrLinkingPaymentMethod)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"55555555-5555-4555-8555-555555555555","price":"123.456789","currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 404, "create: "+errors.ErrLinkingPaymentMethod.Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_InvalidPrice(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = fmt.Errorf("create: %w", errors.ErrInvalidPrice)
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"55555555-5555-4555-8555-555555555555","price":"123.456789","currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, mock.err.Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangePrice_InvalidPrice(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.err = errors.ErrInvalidPrice
	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_price":"123.456789"}`))
	w := httptest.NewRecorder()
	handler.ChangePrice(w, r)
	assertErrorResponse(t, w, 400, errors.ErrInvalidPrice.Error())
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_MissingPrice(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"55555555-5555-4555-8555-555555555555","currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_NullPrice(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"55555555-5555-4555-8555-555555555555","price":null,"currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_MalformedPrice(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"55555555-5555-4555-8555-555555555555","price":"abc","currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_BooleanPrice(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"55555555-5555-4555-8555-555555555555","price":true,"currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_NumericPrice(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"55555555-5555-4555-8555-555555555555","price":123.456789,"currency":"RUB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	if w.Code != 201 {
		t.Fatalf("expected 201, got %d; body: %s", w.Code, w.Body.String())
	}
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangePrice_MissingPrice(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`))
	w := httptest.NewRecorder()
	handler.ChangePrice(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangePrice_NullPrice(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_price":null}`))
	w := httptest.NewRecorder()
	handler.ChangePrice(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangePrice_MalformedPrice(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_price":"abc"}`))
	w := httptest.NewRecorder()
	handler.ChangePrice(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangePrice_BooleanPrice(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_price":true}`))
	w := httptest.NewRecorder()
	handler.ChangePrice(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangePrice_NumericPrice(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_price":123.456789}`))
	w := httptest.NewRecorder()
	handler.ChangePrice(w, r)
	if w.Code != 204 {
		t.Fatalf("expected 204, got %d; body: %s", w.Code, w.Body.String())
	}
	if mock.called != true {
		t.Errorf("expected service called=true, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_MissingCurrency(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"55555555-5555-4555-8555-555555555555","price":"123.456789","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_NullCurrency(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"55555555-5555-4555-8555-555555555555","price":"123.456789","currency":null,"is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_ShortCurrency(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"55555555-5555-4555-8555-555555555555","price":"123.456789","currency":"RU","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_Create_LongCurrency(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111","payment_method_id":"55555555-5555-4555-8555-555555555555","price":"123.456789","currency":"RUBB","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeCurrency_MissingCurrency(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`))
	w := httptest.NewRecorder()
	handler.ChangeCurrency(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeCurrency_NullCurrency(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_currency":null}`))
	w := httptest.NewRecorder()
	handler.ChangeCurrency(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeCurrency_ShortCurrency(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_currency":"RU"}`))
	w := httptest.NewRecorder()
	handler.ChangeCurrency(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_ChangeCurrency_LongCurrency(t *testing.T) {
	mock, handler := setupHandler(t)

	r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_currency":"RUBB"}`))
	w := httptest.NewRecorder()
	handler.ChangeCurrency(w, r)
	assertErrorResponse(t, w, 400, "")
	if mock.called != false {
		t.Errorf("expected service called=false, got %v", mock.called)
	}
}

func TestPlanPaymentMethodHandler_GetForPlan_Empty(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.empty = true
	r := httptest.NewRequest(http.MethodGet, "/api/plan-payment-method/plan", strings.NewReader(`{"plan_id":"11111111-1111-4111-8111-111111111111"}`))
	w := httptest.NewRecorder()
	handler.GetForPlan(w, r)
	if w.Code != http.StatusOK || strings.TrimSpace(w.Body.String()) != "[]" {
		t.Errorf("unexpected response: %d %s", w.Code, w.Body.String())
	}
}
func TestPlanPaymentMethodHandler_ChangeActive_BoolValidation(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		status int
		called bool
		value  bool
	}{
		{"true", `{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","is_active":true}`, http.StatusNoContent, true, true},
		{"false", `{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","is_active":false}`, http.StatusNoContent, true, false},
		{"missing", `{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`, http.StatusBadRequest, false, false},
		{"null", `{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","is_active":null}`, http.StatusBadRequest, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			r := httptest.NewRequest(http.MethodPatch, "/api/plan-payment-method/active", strings.NewReader(tc.body))
			w := httptest.NewRecorder()
			handler.ChangeActive(w, r)
			if w.Code != tc.status {
				t.Errorf("expected %d status code, got %d; body: %s", tc.status, w.Code, w.Body.String())
			}
			if mock.boolCalled != tc.called {
				t.Errorf("expected service called=%v, got %v", tc.called, mock.boolCalled)
			}
			if tc.called && mock.boolValue != tc.value {
				t.Errorf("expected bool %v, got %v", tc.value, mock.boolValue)
			}
			if tc.status == http.StatusBadRequest {
				var got errors.ErrorResponse
				if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if got.Timestamp.IsZero() {
					t.Error("error timestamp is missing")
				}
				if !strings.Contains(got.Message, "IsActive") || !strings.Contains(got.Message, "required") {
					t.Errorf("unexpected validation message: %q", got.Message)
				}
			}
		})
	}
}

type failingRequestBody struct{ closed bool }

func (b *failingRequestBody) Read(_ []byte) (int, error) { return 0, io.ErrUnexpectedEOF }
func (b *failingRequestBody) Close() error               { b.closed = true; return nil }

func TestPlanPaymentMethodHandler_ReadError(t *testing.T) {
	for _, operation := range []string{"Create", "Get", "GetForPlan", "ChangePrice", "ChangeCurrency", "ChangeActive", "Delete"} {
		t.Run(operation, func(t *testing.T) {
			mock, handler := setupHandler(t)
			body := &failingRequestBody{}
			r := httptest.NewRequest(http.MethodPost, "/api/plan-payment-method", nil)
			r.Body = body
			w := httptest.NewRecorder()
			methods := map[string]http.HandlerFunc{"Create": handler.Create, "Get": handler.Get, "GetForPlan": handler.GetForPlan, "ChangePrice": handler.ChangePrice, "ChangeCurrency": handler.ChangeCurrency, "ChangeActive": handler.ChangeActive, "Delete": handler.Delete}
			methods[operation](w, r)
			assertErrorResponse(t, w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
			if mock.called {
				t.Error("service called after read error")
			}
			if !body.closed {
				t.Error("request body was not closed")
			}
		})
	}
}
