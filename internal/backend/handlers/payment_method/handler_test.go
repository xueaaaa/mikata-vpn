package payment_method

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/go-playground/validator/v10"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/service/payment_method"
)

var (
	providerID = uuid.MustParse("11111111-1111-4111-8111-111111111111")
	missingID  = uuid.MustParse("22222222-2222-4222-8222-222222222222")
	internalID = uuid.MustParse("33333333-3333-4333-8333-333333333333")
	inactiveID = uuid.MustParse("44444444-4444-4444-8444-444444444444")
)

type paymentMethodServiceMock struct {
	called     bool
	id         uuid.UUID
	providerID uuid.UUID
	code       string
	name       string
	boolCalled bool
	boolValue  bool
}

func (s *paymentMethodServiceMock) Create(_ context.Context, id uuid.UUID, code string, name string, active bool) (uuid.UUID, error) {
	s.called, s.providerID, s.code, s.name, s.boolValue = true, id, code, name, active
	if code == "exists" {
		return uuid.Nil(), errors.ErrPaymentMethodAlreadyExists
	}
	if code == "linking" {
		return uuid.Nil(), errors.ErrLinkingPaymentProvider
	}
	if code == "internal" {
		return uuid.Nil(), io.ErrUnexpectedEOF
	}
	return uuid.Max(), nil
}

func (s *paymentMethodServiceMock) Get(_ context.Context, id uuid.UUID) (payment_method.PaymentMethod, error) {
	s.called, s.id = true, id
	if id == missingID {
		return payment_method.PaymentMethod{}, errors.ErrPaymentMethodNotFound
	}
	if id == internalID {
		return payment_method.PaymentMethod{}, io.ErrUnexpectedEOF
	}
	return payment_method.PaymentMethod{
		ID: id, ProviderID: providerID, Code: "bank_card", Name: "Bank card", IsActive: id != inactiveID,
		CreatedAt: time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC),
	}, nil
}

func (s *paymentMethodServiceMock) ChangeName(_ context.Context, id uuid.UUID, name string) error {
	s.called, s.id, s.name = true, id, name
	if id == missingID {
		return errors.ErrPaymentMethodNotFound
	}
	if id == internalID {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func (s *paymentMethodServiceMock) ChangeActive(_ context.Context, id uuid.UUID, active bool) error {
	s.called, s.id, s.boolCalled, s.boolValue = true, id, true, active
	if id == missingID {
		return errors.ErrPaymentMethodNotFound
	}
	if id == internalID {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func (s *paymentMethodServiceMock) Delete(_ context.Context, id uuid.UUID) error {
	s.called, s.id = true, id
	if id == missingID {
		return errors.ErrPaymentMethodNotFound
	}
	if id == internalID {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func setupHandler(t *testing.T) (*paymentMethodServiceMock, PaymentMethodHandler) {
	t.Helper()
	mock := &paymentMethodServiceMock{}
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

func TestPaymentMethodHandler_Create(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-method", strings.NewReader(`{"provider_id":"11111111-1111-4111-8111-111111111111","code":"bank_card","name":"Bank card","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	if w.Code != http.StatusCreated {
		t.Errorf("expected %d status code, got %d", http.StatusCreated, w.Code)
	}
	if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}
	var got CreatePaymentMethodResponseDTO
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}
	if got.ID != uuid.Max() {
		t.Errorf("expected ID %v, got %v", uuid.Max(), got.ID)
	}
}

func TestPaymentMethodHandler_Create_InvalidJSON(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-method", strings.NewReader(`{"provider_id":"11111111-1111-4111-8111-111111111111","code":"bank_card","name":"Bank card","is_active":true,}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Create_InvalidCode(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-method", strings.NewReader(`{"provider_id":"11111111-1111-4111-8111-111111111111","code":"ab","name":"Bank card","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Create_MissingCode(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-method", strings.NewReader(`{"provider_id":"11111111-1111-4111-8111-111111111111","name":"Bank card","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Create_PaymentMethodAlreadyExists(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-method", strings.NewReader(`{"provider_id":"11111111-1111-4111-8111-111111111111","code":"exists","name":"Bank card","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusConflict, errors.ErrPaymentMethodAlreadyExists.Error())
}

func TestPaymentMethodHandler_Create_InternalError(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-method", strings.NewReader(`{"provider_id":"11111111-1111-4111-8111-111111111111","code":"internal","name":"Bank card","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
}

func TestPaymentMethodHandler_Create_MissingName(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-method", strings.NewReader(`{"provider_id":"11111111-1111-4111-8111-111111111111","code":"bank_card","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Get(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("expected %d status code, got %d", http.StatusOK, w.Code)
	}
	if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}
	var got payment_method.PaymentMethod
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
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
	if !mock.called || mock.id != uuid.Max() {
		t.Errorf("unexpected service arguments: %+v", mock)
	}
}

func TestPaymentMethodHandler_Get_InvalidJSON(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff",}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Get_InvalidID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/payment-method", strings.NewReader(`{"id":"invalid-uuid"}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Get_MissingID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/payment-method", strings.NewReader(`{}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Get_PaymentMethodNotFound(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/payment-method", strings.NewReader(`{"id":"22222222-2222-4222-8222-222222222222"}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, http.StatusNotFound, errors.ErrPaymentMethodNotFound.Error())
}

func TestPaymentMethodHandler_Get_InternalError(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/payment-method", strings.NewReader(`{"id":"33333333-3333-4333-8333-333333333333"}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
}

func TestPaymentMethodHandler_ChangeName(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method/name", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_name":"Bank card"}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	if w.Code != http.StatusNoContent {
		t.Errorf("expected %d status code, got %d", http.StatusNoContent, w.Code)
	}
	if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

	if !mock.called || mock.id != uuid.Max() || mock.name != "Bank card" {
		t.Errorf("unexpected service arguments: %+v", mock)
	}
}

func TestPaymentMethodHandler_ChangeName_InvalidJSON(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method/name", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_name":"Bank card",}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_ChangeName_InvalidID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method/name", strings.NewReader(`{"id":"invalid-uuid","new_name":"Bank card"}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_ChangeName_MissingID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method/name", strings.NewReader(`{"new_name":"Bank card"}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_ChangeName_PaymentMethodNotFound(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method/name", strings.NewReader(`{"id":"22222222-2222-4222-8222-222222222222","new_name":"Bank card"}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	assertErrorResponse(t, w, http.StatusNotFound, errors.ErrPaymentMethodNotFound.Error())
}

func TestPaymentMethodHandler_ChangeName_InternalError(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method/name", strings.NewReader(`{"id":"33333333-3333-4333-8333-333333333333","new_name":"Bank card"}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	assertErrorResponse(t, w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
}

func TestPaymentMethodHandler_ChangeName_MissingNewName(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method/name", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_ChangeActive(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method/active", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	if w.Code != http.StatusNoContent {
		t.Errorf("expected %d status code, got %d", http.StatusNoContent, w.Code)
	}
	if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

	if !mock.called || mock.id != uuid.Max() || !mock.boolValue {
		t.Errorf("unexpected service arguments: %+v", mock)
	}
}

func TestPaymentMethodHandler_ChangeActive_InvalidJSON(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method/active", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","is_active":true,}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_ChangeActive_InvalidID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method/active", strings.NewReader(`{"id":"invalid-uuid","is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_ChangeActive_MissingID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method/active", strings.NewReader(`{"is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_ChangeActive_PaymentMethodNotFound(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method/active", strings.NewReader(`{"id":"22222222-2222-4222-8222-222222222222","is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, http.StatusNotFound, errors.ErrPaymentMethodNotFound.Error())
}

func TestPaymentMethodHandler_ChangeActive_InternalError(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method/active", strings.NewReader(`{"id":"33333333-3333-4333-8333-333333333333","is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
}

func TestPaymentMethodHandler_Delete(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	if w.Code != http.StatusNoContent {
		t.Errorf("expected %d status code, got %d", http.StatusNoContent, w.Code)
	}
	if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

	if !mock.called || mock.id != uuid.Max() {
		t.Errorf("unexpected service arguments: %+v", mock)
	}
}

func TestPaymentMethodHandler_Delete_InvalidJSON(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/payment-method", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff",}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Delete_InvalidID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/payment-method", strings.NewReader(`{"id":"invalid-uuid"}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Delete_MissingID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/payment-method", strings.NewReader(`{}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Delete_PaymentMethodNotFound(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/payment-method", strings.NewReader(`{"id":"22222222-2222-4222-8222-222222222222"}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, http.StatusNotFound, errors.ErrPaymentMethodNotFound.Error())
}

func TestPaymentMethodHandler_Delete_InternalError(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/payment-method", strings.NewReader(`{"id":"33333333-3333-4333-8333-333333333333"}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
}

func TestPaymentMethodHandler_ChangeActive_BoolValidation(t *testing.T) {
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
			r := httptest.NewRequest(http.MethodPatch, "/api/payment-method/active", strings.NewReader(tc.body))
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

func TestPaymentMethodHandler_Create_MissingProviderID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-method", strings.NewReader(`{"code":"bank_card","name":"Bank card"}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")

	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Create_InvalidProviderID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-method", strings.NewReader(`{"provider_id":"invalid-uuid","code":"bank_card","name":"Bank card"}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")

	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Create_NilProviderID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-method", strings.NewReader(`{"provider_id":"00000000-0000-0000-0000-000000000000","code":"bank_card","name":"Bank card"}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")

	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Create_NullProviderID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-method", strings.NewReader(`{"provider_id":null,"code":"bank_card","name":"Bank card"}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")

	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Create_LinkingPaymentMethod(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-method", strings.NewReader(`{"provider_id":"11111111-1111-4111-8111-111111111111","code":"linking","name":"Bank card"}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusNotFound, errors.ErrLinkingPaymentProvider.Error())
}

func TestPaymentMethodHandler_Get_NilID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/payment-method", strings.NewReader(`{"id":"00000000-0000-0000-0000-000000000000"}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")

	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Get_NullID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/payment-method", strings.NewReader(`{"id":null}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")

	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_ChangeName_NilID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method", strings.NewReader(`{"id":"00000000-0000-0000-0000-000000000000","new_name":"New name"}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")

	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_ChangeName_NullID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method", strings.NewReader(`{"id":null,"new_name":"New name"}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")

	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_ChangeActive_NilID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method", strings.NewReader(`{"id":"00000000-0000-0000-0000-000000000000","is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")

	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_ChangeActive_NullID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-method", strings.NewReader(`{"id":null,"is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")

	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Delete_NilID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/payment-method", strings.NewReader(`{"id":"00000000-0000-0000-0000-000000000000"}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")

	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Delete_NullID(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/payment-method", strings.NewReader(`{"id":null}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")

	if mock.called {
		t.Error("service called for invalid request")
	}
}

func TestPaymentMethodHandler_Create_Arguments(t *testing.T) {
	cases := []struct {
		name, body string
		active     bool
	}{
		{"true", `{"provider_id":"11111111-1111-4111-8111-111111111111","code":"bank_card","name":"Bank card","is_active":true}`, true},
		{"false", `{"provider_id":"11111111-1111-4111-8111-111111111111","code":"bank_card","name":"Bank card","is_active":false}`, false},
		{"missing", `{"provider_id":"11111111-1111-4111-8111-111111111111","code":"bank_card","name":"Bank card"}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			r := httptest.NewRequest(http.MethodPost, "/api/payment-method", strings.NewReader(tc.body))
			w := httptest.NewRecorder()
			handler.Create(w, r)
			if w.Code != http.StatusCreated {
				t.Errorf("expected 201, got %d; body: %s", w.Code, w.Body.String())
			}
			if !mock.called || mock.providerID != providerID || mock.code != "bank_card" || mock.name != "Bank card" || mock.boolValue != tc.active {
				t.Errorf("unexpected create arguments: %+v", mock)
			}
		})
	}
}

type failingRequestBody struct{ closed bool }

func (b *failingRequestBody) Read(_ []byte) (int, error) { return 0, io.ErrUnexpectedEOF }
func (b *failingRequestBody) Close() error               { b.closed = true; return nil }

func TestPaymentMethodHandler_ReadError(t *testing.T) {
	for _, operation := range []string{"Create", "Get", "ChangeName", "ChangeActive", "Delete"} {
		t.Run(operation, func(t *testing.T) {
			mock, handler := setupHandler(t)
			body := &failingRequestBody{}
			r := httptest.NewRequest(http.MethodPost, "/api/payment-method", nil)
			r.Body = body
			w := httptest.NewRecorder()
			methods := map[string]http.HandlerFunc{"Create": handler.Create, "Get": handler.Get, "ChangeName": handler.ChangeName, "ChangeActive": handler.ChangeActive, "Delete": handler.Delete}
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
