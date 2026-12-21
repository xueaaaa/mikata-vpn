package payment_provider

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
	"github.com/xueaaaa/mikata-vpn/internal/service/payment_provider"
)

type paymentProviderServiceMock struct {
	boolCalled bool
	boolValue  bool
}

func (s *paymentProviderServiceMock) Create(_ context.Context, code string, _ string, _ bool) (uuid.UUID, error) {
	if code == "exists" {
		return uuid.Nil(), errors.ErrPaymentProviderAlreadyExists
	}
	if code == "internal" {
		return uuid.Nil(), io.ErrUnexpectedEOF
	}
	return uuid.Max(), nil
}

func (s *paymentProviderServiceMock) GetByID(ctx context.Context, id uuid.UUID) (payment_provider.PaymentProvider, error) {
	switch id.String() {
	case uuid.Max().String():
		return s.Get(ctx, "yookassa")
	case "00000000-0000-0000-0000-000000000001":
		return s.Get(ctx, "missing")
	default:
		return s.Get(ctx, "internal")
	}
}

func (s *paymentProviderServiceMock) Get(_ context.Context, code string) (payment_provider.PaymentProvider, error) {
	if code == "missing" {
		return payment_provider.PaymentProvider{}, errors.ErrPaymentProviderNotFound
	}
	if code == "internal" {
		return payment_provider.PaymentProvider{}, io.ErrUnexpectedEOF
	}
	return payment_provider.PaymentProvider{
		ID: uuid.Max(), Code: code, Name: "YooKassa", IsActive: true,
		CreatedAt: time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC),
	}, nil
}

func (s *paymentProviderServiceMock) ChangeName(_ context.Context, code string, _ string) error {
	if code == "missing" {
		return errors.ErrPaymentProviderNotFound
	}
	if code == "internal" {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func (s *paymentProviderServiceMock) ChangeActive(_ context.Context, code string, isActive bool) error {
	s.boolCalled = true
	s.boolValue = isActive
	if code == "missing" {
		return errors.ErrPaymentProviderNotFound
	}
	if code == "internal" {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func (s *paymentProviderServiceMock) Delete(_ context.Context, code string) error {
	if code == "missing" {
		return errors.ErrPaymentProviderNotFound
	}
	if code == "internal" {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func setupHandler(t *testing.T) (*paymentProviderServiceMock, PaymentProviderHandler) {
	t.Helper()
	mock := &paymentProviderServiceMock{}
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

func TestPaymentProviderHandler_Create(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-provider", strings.NewReader(`{"code":"yookassa","name":"YooKassa","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	if w.Code != http.StatusCreated {
		t.Errorf("expected %d status code, got %d", http.StatusCreated, w.Code)
	}
	if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}
	var got CreatePaymentProviderResponseDTO
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}
	if got.ID != uuid.Max() {
		t.Errorf("expected ID %v, got %v", uuid.Max(), got.ID)
	}
}

func TestPaymentProviderHandler_Create_InvalidJSON(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-provider", strings.NewReader(`{"code":"yookassa","name":"YooKassa","is_active":true,}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
}

func TestPaymentProviderHandler_Create_InvalidCode(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-provider", strings.NewReader(`{"code":"ab","name":"YooKassa","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
}

func TestPaymentProviderHandler_Create_MissingCode(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-provider", strings.NewReader(`{"name":"YooKassa","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
}

func TestPaymentProviderHandler_Create_PaymentProviderAlreadyExists(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-provider", strings.NewReader(`{"code":"exists","name":"YooKassa","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusConflict, errors.ErrPaymentProviderAlreadyExists.Error())
}

func TestPaymentProviderHandler_Create_InternalError(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-provider", strings.NewReader(`{"code":"internal","name":"YooKassa","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
}

func TestPaymentProviderHandler_Create_MissingName(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPost, "/api/payment-provider", strings.NewReader(`{"code":"yookassa","is_active":true}`))
	w := httptest.NewRecorder()
	handler.Create(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
}

func TestPaymentProviderHandler_Get(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/payment-provider", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("expected %d status code, got %d", http.StatusOK, w.Code)
	}
	if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}
	var got payment_provider.PaymentProvider
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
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

func TestPaymentProviderHandler_Get_InvalidJSON(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/payment-provider", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff",}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
}

func TestPaymentProviderHandler_Get_InvalidID(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/payment-provider", strings.NewReader(`{"id":"ab"}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
}

func TestPaymentProviderHandler_Get_MissingID(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/payment-provider", strings.NewReader(`{}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
}

func TestPaymentProviderHandler_Get_PaymentProviderNotFound(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/payment-provider", strings.NewReader(`{"id":"00000000-0000-0000-0000-000000000001"}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, http.StatusNotFound, errors.ErrPaymentProviderNotFound.Error())
}

func TestPaymentProviderHandler_Get_InternalError(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/payment-provider", strings.NewReader(`{"id":"00000000-0000-0000-0000-000000000002"}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	assertErrorResponse(t, w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
}

func TestPaymentProviderHandler_ChangeName(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-provider/name", strings.NewReader(`{"code":"yookassa","new_name":"YooKassa"}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	if w.Code != http.StatusNoContent {
		t.Errorf("expected %d status code, got %d", http.StatusNoContent, w.Code)
	}
	if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

}

func TestPaymentProviderHandler_ChangeName_InvalidJSON(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-provider/name", strings.NewReader(`{"code":"yookassa","new_name":"YooKassa",}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
}

func TestPaymentProviderHandler_ChangeName_InvalidCode(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-provider/name", strings.NewReader(`{"code":"ab","new_name":"YooKassa"}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
}

func TestPaymentProviderHandler_ChangeName_MissingCode(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-provider/name", strings.NewReader(`{"new_name":"YooKassa"}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
}

func TestPaymentProviderHandler_ChangeName_PaymentProviderNotFound(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-provider/name", strings.NewReader(`{"code":"missing","new_name":"YooKassa"}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	assertErrorResponse(t, w, http.StatusNotFound, errors.ErrPaymentProviderNotFound.Error())
}

func TestPaymentProviderHandler_ChangeName_InternalError(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-provider/name", strings.NewReader(`{"code":"internal","new_name":"YooKassa"}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	assertErrorResponse(t, w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
}

func TestPaymentProviderHandler_ChangeName_MissingNewName(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-provider/name", strings.NewReader(`{"code":"yookassa"}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
}

func TestPaymentProviderHandler_ChangeActive(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-provider/active", strings.NewReader(`{"code":"yookassa","is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	if w.Code != http.StatusNoContent {
		t.Errorf("expected %d status code, got %d", http.StatusNoContent, w.Code)
	}
	if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

}

func TestPaymentProviderHandler_ChangeActive_InvalidJSON(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-provider/active", strings.NewReader(`{"code":"yookassa","is_active":true,}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
}

func TestPaymentProviderHandler_ChangeActive_InvalidCode(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-provider/active", strings.NewReader(`{"code":"ab","is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
}

func TestPaymentProviderHandler_ChangeActive_MissingCode(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-provider/active", strings.NewReader(`{"is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
}

func TestPaymentProviderHandler_ChangeActive_PaymentProviderNotFound(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-provider/active", strings.NewReader(`{"code":"missing","is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, http.StatusNotFound, errors.ErrPaymentProviderNotFound.Error())
}

func TestPaymentProviderHandler_ChangeActive_InternalError(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/payment-provider/active", strings.NewReader(`{"code":"internal","is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	assertErrorResponse(t, w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
}

func TestPaymentProviderHandler_Delete(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/payment-provider", strings.NewReader(`{"code":"yookassa"}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	if w.Code != http.StatusNoContent {
		t.Errorf("expected %d status code, got %d", http.StatusNoContent, w.Code)
	}
	if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

}

func TestPaymentProviderHandler_Delete_InvalidJSON(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/payment-provider", strings.NewReader(`{"code":"yookassa",}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
}

func TestPaymentProviderHandler_Delete_InvalidCode(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/payment-provider", strings.NewReader(`{"code":"ab"}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
}

func TestPaymentProviderHandler_Delete_MissingCode(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/payment-provider", strings.NewReader(`{}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, http.StatusBadRequest, "")
}

func TestPaymentProviderHandler_Delete_PaymentProviderNotFound(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/payment-provider", strings.NewReader(`{"code":"missing"}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, http.StatusNotFound, errors.ErrPaymentProviderNotFound.Error())
}

func TestPaymentProviderHandler_Delete_InternalError(t *testing.T) {
	_, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/payment-provider", strings.NewReader(`{"code":"internal"}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	assertErrorResponse(t, w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
}

func TestPaymentProviderHandler_ChangeActive_BoolValidation(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		status int
		called bool
		value  bool
	}{
		{"true", `{"code":"yookassa","is_active":true}`, http.StatusNoContent, true, true},
		{"false", `{"code":"yookassa","is_active":false}`, http.StatusNoContent, true, false},
		{"missing", `{"code":"yookassa"}`, http.StatusBadRequest, false, false},
		{"null", `{"code":"yookassa","is_active":null}`, http.StatusBadRequest, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			r := httptest.NewRequest(http.MethodPatch, "/api/payment-provider/active", strings.NewReader(tc.body))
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
