package plan

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/go-playground/validator/v10"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
	service "github.com/xueaaaa/mikata-vpn/internal/service/plan"
)

type planServiceMock struct {
	called      bool
	ctx         context.Context
	id          uuid.UUID
	name        string
	description *string
	devices     int
	traffic     *int
	days        int
	active      bool
	err         error
	plan        service.Plan
	plans       []service.Plan
}

func (s *planServiceMock) Create(ctx context.Context, name string, description *string, devices int, traffic *int, days int, active bool) (uuid.UUID, error) {
	s.called, s.ctx, s.name, s.description, s.devices, s.traffic, s.days, s.active = true, ctx, name, description, devices, traffic, days, active
	if s.err != nil {
		return uuid.Nil(), s.err
	}
	return uuid.Max(), nil
}

func (s *planServiceMock) Get(ctx context.Context, id uuid.UUID) (service.Plan, error) {
	s.called, s.ctx, s.id = true, ctx, id
	return s.plan, s.err
}

func (s *planServiceMock) GetAll(ctx context.Context) ([]service.Plan, error) {
	s.called, s.ctx = true, ctx
	return s.plans, s.err
}

func (s *planServiceMock) ChangeName(ctx context.Context, id uuid.UUID, name string) error {
	s.called, s.ctx, s.id = true, ctx, id
	s.name = name
	return s.err
}

func (s *planServiceMock) ChangeDescription(ctx context.Context, id uuid.UUID, description *string) error {
	s.called, s.ctx, s.id = true, ctx, id
	s.description = description
	return s.err
}

func (s *planServiceMock) ChangeDevicesSupported(ctx context.Context, id uuid.UUID, devices int) error {
	s.called, s.ctx, s.id = true, ctx, id
	s.devices = devices
	return s.err
}

func (s *planServiceMock) ChangeTrafficLimit(ctx context.Context, id uuid.UUID, traffic *int) error {
	s.called, s.ctx, s.id = true, ctx, id
	s.traffic = traffic
	return s.err
}

func (s *planServiceMock) ChangeDuration(ctx context.Context, id uuid.UUID, days int) error {
	s.called, s.ctx, s.id = true, ctx, id
	s.days = days
	return s.err
}

func (s *planServiceMock) ChangeActive(ctx context.Context, id uuid.UUID, active bool) error {
	s.called, s.ctx, s.id = true, ctx, id
	s.active = active
	return s.err
}

func (s *planServiceMock) Delete(ctx context.Context, id uuid.UUID) error {
	s.called, s.ctx, s.id = true, ctx, id

	return s.err
}

var _ service.PlanService = (*planServiceMock)(nil)

func setupHandler(t *testing.T) (*planServiceMock, PlanHandler) {
	t.Helper()
	description, traffic := "Monthly plan", 100
	created := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	mock := &planServiceMock{plan: service.Plan{
		ID: uuid.Max(), Name: "Standard", Description: &description, DevicesSupported: 5,
		TrafficLimitGB: &traffic, Duration: 720 * time.Hour, IsActive: true,
		CreatedAt: created, UpdatedAt: created.Add(time.Hour),
	}}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return mock, NewHandler(mock, validator.New(validator.WithRequiredStructEnabled()), logger)
}

func assertErrorResponse(t *testing.T, w *httptest.ResponseRecorder, status int, message string) {
	t.Helper()
	if w.Code != status {
		t.Errorf("expected %d status code, got %d; body: %s", status, w.Code, w.Body.String())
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

func TestPlanHandler_Create(t *testing.T) {
	for _, tc := range []struct {
		name, body  string
		description *string
		traffic     *int
		active      bool
	}{
		{"limited", `{"name":"Standard","description":"Monthly plan","devices_supported":5,"traffic_limit_gb":100,"duration_days":30,"is_active":true}`, stringPointer("Monthly plan"), intPointer(100), true},
		{"unlimited", `{"name":"Standard","devices_supported":5,"duration_days":30}`, nil, nil, false},
		{"null", `{"name":"Standard","description":null,"devices_supported":5,"traffic_limit_gb":null,"duration_days":30,"is_active":false}`, nil, nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			r := httptest.NewRequest(http.MethodPost, "/api/plan", strings.NewReader(tc.body))
			w := httptest.NewRecorder()
			handler.Create(w, r)
			if w.Code != http.StatusCreated {
				t.Fatalf("expected 201, got %d; body: %s", w.Code, w.Body.String())
			}
			if w.Header().Get("Content-Type") != "application/json" {
				t.Error("wrong Content-Type")
			}
			var got CreatePlanResponseDTO
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if got.ID != uuid.Max() {
				t.Errorf("unexpected ID: %v", got.ID)
			}
			if !mock.called || mock.ctx != r.Context() || mock.name != "Standard" || !reflect.DeepEqual(mock.description, tc.description) || mock.devices != 5 || !reflect.DeepEqual(mock.traffic, tc.traffic) || mock.days != 30 || mock.active != tc.active {
				t.Errorf("unexpected service arguments: %+v", mock)
			}
		})
	}
}

func stringPointer(value string) *string { return &value }
func intPointer(value int) *int          { return &value }

func TestPlanHandler_Create_InvalidFields(t *testing.T) {
	for _, tc := range []struct {
		name, field string
		value       any
		missing     bool
	}{
		{"missing name", "name", nil, true},
		{"short name", "name", "ab", false},
		{"missing devices", "devices_supported", nil, true},
		{"zero devices", "devices_supported", 0, false},
		{"negative devices", "devices_supported", -1, false},
		{"too many devices", "devices_supported", 101, false},
		{"zero traffic", "traffic_limit_gb", 0, false},
		{"negative traffic", "traffic_limit_gb", -1, false},
		{"missing duration", "duration_days", nil, true},
		{"zero duration", "duration_days", 0, false},
		{"negative duration", "duration_days", -1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			body := map[string]any{"name": "Standard", "devices_supported": 5, "duration_days": 30}
			if tc.missing {
				delete(body, tc.field)
			} else {
				body[tc.field] = tc.value
			}
			data, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest(http.MethodPost, "/api/plan", strings.NewReader(string(data)))
			w := httptest.NewRecorder()
			handler.Create(w, r)
			assertErrorResponse(t, w, http.StatusBadRequest, "")
			if mock.called {
				t.Error("service called for invalid request")
			}
		})
	}
}

func TestPlanHandler_Create_Error(t *testing.T) {
	for _, tc := range []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"invalid devices", errors.ErrInvalidDevicesCount, http.StatusBadRequest, errors.ErrInvalidDevicesCount.Error()},
		{"invalid traffic", errors.ErrInvalidTrafficLimit, http.StatusBadRequest, errors.ErrInvalidTrafficLimit.Error()},
		{"invalid duration", errors.ErrInvalidDurationDays, http.StatusBadRequest, errors.ErrInvalidDurationDays.Error()},
		{"wrapped domain error", fmt.Errorf("create: %w", errors.ErrInvalidDevicesCount), http.StatusBadRequest, "create: " + errors.ErrInvalidDevicesCount.Error()},
		{"internal", io.ErrUnexpectedEOF, http.StatusInternalServerError, errors.ErrInternalServerError.Error()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			mock.err = tc.err
			r := httptest.NewRequest(http.MethodPost, "/api/plan", strings.NewReader(`{"name":"Standard","devices_supported":5,"duration_days":30}`))
			w := httptest.NewRecorder()
			handler.Create(w, r)
			assertErrorResponse(t, w, tc.status, tc.message)
			if !mock.called {
				t.Error("service was not called")
			}
		})
	}
}

func TestPlanHandler_Get(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodGet, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`))
	w := httptest.NewRecorder()
	handler.Get(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d; body: %s", http.StatusOK, w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("wrong Content-Type")
	}
	if !mock.called || mock.ctx != r.Context() || mock.id != uuid.Max() || false {
		t.Errorf("unexpected service arguments: %+v", mock)
	}
	var got service.Plan
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !reflect.DeepEqual(got, mock.plan) {
		t.Errorf("expected %+v, got %+v", mock.plan, got)
	}
}

func TestPlanHandler_Get_Error(t *testing.T) {
	for _, tc := range []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"not found", errors.ErrPlanNotFound, http.StatusNotFound, errors.ErrPlanNotFound.Error()},
		{"wrapped not found", fmt.Errorf("operation: %w", errors.ErrPlanNotFound), http.StatusNotFound, "operation: " + errors.ErrPlanNotFound.Error()},
		{"internal", io.ErrUnexpectedEOF, http.StatusInternalServerError, errors.ErrInternalServerError.Error()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			mock.err = tc.err
			r := httptest.NewRequest(http.MethodGet, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`))
			w := httptest.NewRecorder()
			handler.Get(w, r)
			assertErrorResponse(t, w, tc.status, tc.message)
			if !mock.called || mock.id != uuid.Max() {
				t.Errorf("unexpected service arguments: %+v", mock)
			}
		})
	}
}

func TestPlanHandler_Get_InvalidID(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   any
		missing bool
	}{
		{"invalid", "invalid-uuid", false},
		{"missing", nil, true},
		{"nil", "00000000-0000-0000-0000-000000000000", false},
		{"null", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			body := map[string]any{}
			if !tc.missing {
				body["id"] = tc.value
			}
			data, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest(http.MethodGet, "/api/plan", strings.NewReader(string(data)))
			w := httptest.NewRecorder()
			handler.Get(w, r)
			assertErrorResponse(t, w, http.StatusBadRequest, "")
			if mock.called {
				t.Error("service called for invalid request")
			}
		})
	}
}

func TestPlanHandler_ChangeName(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_name":"New name"}`))
	w := httptest.NewRecorder()
	handler.ChangeName(w, r)
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected %d, got %d; body: %s", http.StatusNoContent, w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("wrong Content-Type")
	}
	if !mock.called || mock.ctx != r.Context() || mock.id != uuid.Max() || mock.name != "New name" {
		t.Errorf("unexpected service arguments: %+v", mock)
	}

}

func TestPlanHandler_ChangeName_Error(t *testing.T) {
	for _, tc := range []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"not found", errors.ErrPlanNotFound, http.StatusNotFound, errors.ErrPlanNotFound.Error()},
		{"wrapped not found", fmt.Errorf("operation: %w", errors.ErrPlanNotFound), http.StatusNotFound, "operation: " + errors.ErrPlanNotFound.Error()},
		{"internal", io.ErrUnexpectedEOF, http.StatusInternalServerError, errors.ErrInternalServerError.Error()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			mock.err = tc.err
			r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_name":"New name"}`))
			w := httptest.NewRecorder()
			handler.ChangeName(w, r)
			assertErrorResponse(t, w, tc.status, tc.message)
			if !mock.called || mock.id != uuid.Max() {
				t.Errorf("unexpected service arguments: %+v", mock)
			}
		})
	}
}

func TestPlanHandler_ChangeName_InvalidID(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   any
		missing bool
	}{
		{"invalid", "invalid-uuid", false},
		{"missing", nil, true},
		{"nil", "00000000-0000-0000-0000-000000000000", false},
		{"null", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			body := map[string]any{"new_name": "New name"}
			if !tc.missing {
				body["id"] = tc.value
			}
			data, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(string(data)))
			w := httptest.NewRecorder()
			handler.ChangeName(w, r)
			assertErrorResponse(t, w, http.StatusBadRequest, "")
			if mock.called {
				t.Error("service called for invalid request")
			}
		})
	}
}

func TestPlanHandler_ChangeDescription(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_description":"Updated description"}`))
	w := httptest.NewRecorder()
	handler.ChangeDescription(w, r)
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected %d, got %d; body: %s", http.StatusNoContent, w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("wrong Content-Type")
	}
	if !mock.called || mock.ctx != r.Context() || mock.id != uuid.Max() || mock.description == nil || *mock.description != "Updated description" {
		t.Errorf("unexpected service arguments: %+v", mock)
	}

}

func TestPlanHandler_ChangeDescription_Error(t *testing.T) {
	for _, tc := range []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"not found", errors.ErrPlanNotFound, http.StatusNotFound, errors.ErrPlanNotFound.Error()},
		{"wrapped not found", fmt.Errorf("operation: %w", errors.ErrPlanNotFound), http.StatusNotFound, "operation: " + errors.ErrPlanNotFound.Error()},
		{"internal", io.ErrUnexpectedEOF, http.StatusInternalServerError, errors.ErrInternalServerError.Error()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			mock.err = tc.err
			r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_description":"Updated description"}`))
			w := httptest.NewRecorder()
			handler.ChangeDescription(w, r)
			assertErrorResponse(t, w, tc.status, tc.message)
			if !mock.called || mock.id != uuid.Max() {
				t.Errorf("unexpected service arguments: %+v", mock)
			}
		})
	}
}

func TestPlanHandler_ChangeDescription_InvalidID(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   any
		missing bool
	}{
		{"invalid", "invalid-uuid", false},
		{"missing", nil, true},
		{"nil", "00000000-0000-0000-0000-000000000000", false},
		{"null", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			body := map[string]any{"new_description": "Updated description"}
			if !tc.missing {
				body["id"] = tc.value
			}
			data, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(string(data)))
			w := httptest.NewRecorder()
			handler.ChangeDescription(w, r)
			assertErrorResponse(t, w, http.StatusBadRequest, "")
			if mock.called {
				t.Error("service called for invalid request")
			}
		})
	}
}

func TestPlanHandler_ChangeDevicesSupported(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_devices_supported":5}`))
	w := httptest.NewRecorder()
	handler.ChangeDevicesSupported(w, r)
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected %d, got %d; body: %s", http.StatusNoContent, w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("wrong Content-Type")
	}
	if !mock.called || mock.ctx != r.Context() || mock.id != uuid.Max() || mock.devices != 5 {
		t.Errorf("unexpected service arguments: %+v", mock)
	}

}

func TestPlanHandler_ChangeDevicesSupported_Error(t *testing.T) {
	for _, tc := range []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"not found", errors.ErrPlanNotFound, http.StatusNotFound, errors.ErrPlanNotFound.Error()},
		{"wrapped not found", fmt.Errorf("operation: %w", errors.ErrPlanNotFound), http.StatusNotFound, "operation: " + errors.ErrPlanNotFound.Error()},
		{"internal", io.ErrUnexpectedEOF, http.StatusInternalServerError, errors.ErrInternalServerError.Error()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			mock.err = tc.err
			r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_devices_supported":5}`))
			w := httptest.NewRecorder()
			handler.ChangeDevicesSupported(w, r)
			assertErrorResponse(t, w, tc.status, tc.message)
			if !mock.called || mock.id != uuid.Max() {
				t.Errorf("unexpected service arguments: %+v", mock)
			}
		})
	}
}

func TestPlanHandler_ChangeDevicesSupported_InvalidID(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   any
		missing bool
	}{
		{"invalid", "invalid-uuid", false},
		{"missing", nil, true},
		{"nil", "00000000-0000-0000-0000-000000000000", false},
		{"null", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			body := map[string]any{"new_devices_supported": 5}
			if !tc.missing {
				body["id"] = tc.value
			}
			data, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(string(data)))
			w := httptest.NewRecorder()
			handler.ChangeDevicesSupported(w, r)
			assertErrorResponse(t, w, http.StatusBadRequest, "")
			if mock.called {
				t.Error("service called for invalid request")
			}
		})
	}
}

func TestPlanHandler_ChangeTrafficLimit(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_traffic_limit_gb":200}`))
	w := httptest.NewRecorder()
	handler.ChangeTrafficLimit(w, r)
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected %d, got %d; body: %s", http.StatusNoContent, w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("wrong Content-Type")
	}
	if !mock.called || mock.ctx != r.Context() || mock.id != uuid.Max() || mock.traffic == nil || *mock.traffic != 200 {
		t.Errorf("unexpected service arguments: %+v", mock)
	}

}

func TestPlanHandler_ChangeTrafficLimit_Error(t *testing.T) {
	for _, tc := range []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"not found", errors.ErrPlanNotFound, http.StatusNotFound, errors.ErrPlanNotFound.Error()},
		{"wrapped not found", fmt.Errorf("operation: %w", errors.ErrPlanNotFound), http.StatusNotFound, "operation: " + errors.ErrPlanNotFound.Error()},
		{"internal", io.ErrUnexpectedEOF, http.StatusInternalServerError, errors.ErrInternalServerError.Error()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			mock.err = tc.err
			r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_traffic_limit_gb":200}`))
			w := httptest.NewRecorder()
			handler.ChangeTrafficLimit(w, r)
			assertErrorResponse(t, w, tc.status, tc.message)
			if !mock.called || mock.id != uuid.Max() {
				t.Errorf("unexpected service arguments: %+v", mock)
			}
		})
	}
}

func TestPlanHandler_ChangeTrafficLimit_InvalidID(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   any
		missing bool
	}{
		{"invalid", "invalid-uuid", false},
		{"missing", nil, true},
		{"nil", "00000000-0000-0000-0000-000000000000", false},
		{"null", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			body := map[string]any{"new_traffic_limit_gb": 200}
			if !tc.missing {
				body["id"] = tc.value
			}
			data, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(string(data)))
			w := httptest.NewRecorder()
			handler.ChangeTrafficLimit(w, r)
			assertErrorResponse(t, w, http.StatusBadRequest, "")
			if mock.called {
				t.Error("service called for invalid request")
			}
		})
	}
}

func TestPlanHandler_ChangeDuration(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_duration_days":90}`))
	w := httptest.NewRecorder()
	handler.ChangeDuration(w, r)
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected %d, got %d; body: %s", http.StatusNoContent, w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("wrong Content-Type")
	}
	if !mock.called || mock.ctx != r.Context() || mock.id != uuid.Max() || mock.days != 90 {
		t.Errorf("unexpected service arguments: %+v", mock)
	}

}

func TestPlanHandler_ChangeDuration_Error(t *testing.T) {
	for _, tc := range []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"not found", errors.ErrPlanNotFound, http.StatusNotFound, errors.ErrPlanNotFound.Error()},
		{"wrapped not found", fmt.Errorf("operation: %w", errors.ErrPlanNotFound), http.StatusNotFound, "operation: " + errors.ErrPlanNotFound.Error()},
		{"internal", io.ErrUnexpectedEOF, http.StatusInternalServerError, errors.ErrInternalServerError.Error()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			mock.err = tc.err
			r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","new_duration_days":90}`))
			w := httptest.NewRecorder()
			handler.ChangeDuration(w, r)
			assertErrorResponse(t, w, tc.status, tc.message)
			if !mock.called || mock.id != uuid.Max() {
				t.Errorf("unexpected service arguments: %+v", mock)
			}
		})
	}
}

func TestPlanHandler_ChangeDuration_InvalidID(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   any
		missing bool
	}{
		{"invalid", "invalid-uuid", false},
		{"missing", nil, true},
		{"nil", "00000000-0000-0000-0000-000000000000", false},
		{"null", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			body := map[string]any{"new_duration_days": 90}
			if !tc.missing {
				body["id"] = tc.value
			}
			data, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(string(data)))
			w := httptest.NewRecorder()
			handler.ChangeDuration(w, r)
			assertErrorResponse(t, w, http.StatusBadRequest, "")
			if mock.called {
				t.Error("service called for invalid request")
			}
		})
	}
}

func TestPlanHandler_ChangeActive(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","is_active":true}`))
	w := httptest.NewRecorder()
	handler.ChangeActive(w, r)
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected %d, got %d; body: %s", http.StatusNoContent, w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("wrong Content-Type")
	}
	if !mock.called || mock.ctx != r.Context() || mock.id != uuid.Max() || !mock.active {
		t.Errorf("unexpected service arguments: %+v", mock)
	}

}

func TestPlanHandler_ChangeActive_Error(t *testing.T) {
	for _, tc := range []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"not found", errors.ErrPlanNotFound, http.StatusNotFound, errors.ErrPlanNotFound.Error()},
		{"wrapped not found", fmt.Errorf("operation: %w", errors.ErrPlanNotFound), http.StatusNotFound, "operation: " + errors.ErrPlanNotFound.Error()},
		{"internal", io.ErrUnexpectedEOF, http.StatusInternalServerError, errors.ErrInternalServerError.Error()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			mock.err = tc.err
			r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff","is_active":true}`))
			w := httptest.NewRecorder()
			handler.ChangeActive(w, r)
			assertErrorResponse(t, w, tc.status, tc.message)
			if !mock.called || mock.id != uuid.Max() {
				t.Errorf("unexpected service arguments: %+v", mock)
			}
		})
	}
}

func TestPlanHandler_ChangeActive_InvalidID(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   any
		missing bool
	}{
		{"invalid", "invalid-uuid", false},
		{"missing", nil, true},
		{"nil", "00000000-0000-0000-0000-000000000000", false},
		{"null", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			body := map[string]any{"is_active": true}
			if !tc.missing {
				body["id"] = tc.value
			}
			data, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(string(data)))
			w := httptest.NewRecorder()
			handler.ChangeActive(w, r)
			assertErrorResponse(t, w, http.StatusBadRequest, "")
			if mock.called {
				t.Error("service called for invalid request")
			}
		})
	}
}

func TestPlanHandler_Delete(t *testing.T) {
	mock, handler := setupHandler(t)
	r := httptest.NewRequest(http.MethodDelete, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`))
	w := httptest.NewRecorder()
	handler.Delete(w, r)
	if w.Code != http.StatusNoContent {
		t.Fatalf("expected %d, got %d; body: %s", http.StatusNoContent, w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Error("wrong Content-Type")
	}
	if !mock.called || mock.ctx != r.Context() || mock.id != uuid.Max() || false {
		t.Errorf("unexpected service arguments: %+v", mock)
	}

}

func TestPlanHandler_Delete_Error(t *testing.T) {
	for _, tc := range []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"not found", errors.ErrPlanNotFound, http.StatusNotFound, errors.ErrPlanNotFound.Error()},
		{"wrapped not found", fmt.Errorf("operation: %w", errors.ErrPlanNotFound), http.StatusNotFound, "operation: " + errors.ErrPlanNotFound.Error()},
		{"internal", io.ErrUnexpectedEOF, http.StatusInternalServerError, errors.ErrInternalServerError.Error()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			mock.err = tc.err
			r := httptest.NewRequest(http.MethodDelete, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`))
			w := httptest.NewRecorder()
			handler.Delete(w, r)
			assertErrorResponse(t, w, tc.status, tc.message)
			if !mock.called || mock.id != uuid.Max() {
				t.Errorf("unexpected service arguments: %+v", mock)
			}
		})
	}
}

func TestPlanHandler_Delete_InvalidID(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   any
		missing bool
	}{
		{"invalid", "invalid-uuid", false},
		{"missing", nil, true},
		{"nil", "00000000-0000-0000-0000-000000000000", false},
		{"null", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			body := map[string]any{}
			if !tc.missing {
				body["id"] = tc.value
			}
			data, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest(http.MethodDelete, "/api/plan", strings.NewReader(string(data)))
			w := httptest.NewRecorder()
			handler.Delete(w, r)
			assertErrorResponse(t, w, http.StatusBadRequest, "")
			if mock.called {
				t.Error("service called for invalid request")
			}
		})
	}
}

func TestPlanHandler_GetAll(t *testing.T) {
	for _, name := range []string{"plans", "empty"} {
		t.Run(name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			mock.plans = []service.Plan{}
			if name == "plans" {
				mock.plans = []service.Plan{mock.plan, {ID: uuid.MustParse("11111111-1111-4111-8111-111111111111"), Name: "Unlimited", DevicesSupported: 1, Duration: 24 * time.Hour}}
			}
			r := httptest.NewRequest(http.MethodGet, "/api/plans", nil)
			w := httptest.NewRecorder()
			handler.GetAll(w, r)
			if w.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d", w.Code)
			}
			if w.Header().Get("Content-Type") != "application/json" {
				t.Error("wrong Content-Type")
			}
			var got []service.Plan
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if !reflect.DeepEqual(got, mock.plans) {
				t.Errorf("expected %+v, got %+v", mock.plans, got)
			}
			if !mock.called || mock.ctx != r.Context() {
				t.Errorf("unexpected service arguments: %+v", mock)
			}
		})
	}
}

func TestPlanHandler_GetAll_Error(t *testing.T) {
	for _, err := range []error{errors.ErrNoPlans, io.ErrUnexpectedEOF} {
		t.Run(err.Error(), func(t *testing.T) {
			mock, handler := setupHandler(t)
			mock.err = err
			w := httptest.NewRecorder()
			handler.GetAll(w, httptest.NewRequest(http.MethodGet, "/api/plans", nil))
			assertErrorResponse(t, w, http.StatusInternalServerError, errors.ErrInternalServerError.Error())
			if !mock.called {
				t.Error("service was not called")
			}
		})
	}
}

func TestPlanHandler_Get_NullableFields(t *testing.T) {
	mock, handler := setupHandler(t)
	mock.plan.Description, mock.plan.TrafficLimitGB, mock.plan.IsActive = nil, nil, false
	w := httptest.NewRecorder()
	handler.Get(w, httptest.NewRequest(http.MethodGet, "/api/plan", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"}`)))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"description", "traffic_limit"} {
		value, exists := got[field]
		if !exists || value != nil {
			t.Errorf("expected %s: null, got %v (exists=%v)", field, value, exists)
		}
	}
	if got["is_active"] != false {
		t.Errorf("expected inactive plan, got %v", got["is_active"])
	}
	if got["duration"] != float64(720*time.Hour) {
		t.Errorf("unexpected duration: %v", got["duration"])
	}
}

func TestPlanHandler_ChangeActive_BoolValidation(t *testing.T) {
	for _, tc := range []struct {
		name, field    string
		status         int
		called, active bool
	}{
		{"true", `,"is_active":true`, http.StatusNoContent, true, true},
		{"false", `,"is_active":false`, http.StatusNoContent, true, false},
		{"missing", "", http.StatusBadRequest, false, false},
		{"null", `,"is_active":null`, http.StatusBadRequest, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock, handler := setupHandler(t)
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodPatch, "/api/plan/active", strings.NewReader(`{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff"`+tc.field+"}"))
			handler.ChangeActive(w, r)
			if tc.status == http.StatusBadRequest {
				assertErrorResponse(t, w, tc.status, "")
			} else if w.Code != tc.status {
				t.Errorf("expected %d, got %d; body: %s", tc.status, w.Code, w.Body.String())
			}
			if mock.called != tc.called {
				t.Errorf("expected service called=%v, got %v", tc.called, mock.called)
			}
			if tc.called && mock.active != tc.active {
				t.Errorf("expected active=%v, got %v", tc.active, mock.active)
			}
		})
	}
}

func TestPlanHandler_ChangeFields_Validation(t *testing.T) {
	for _, tc := range []struct {
		name   string
		method func(PlanHandler) http.HandlerFunc
		field  string
		values []any
	}{
		{"name", func(h PlanHandler) http.HandlerFunc { return h.ChangeName }, "new_name", []any{nil, "", "ab"}},
		{"devices", func(h PlanHandler) http.HandlerFunc { return h.ChangeDevicesSupported }, "new_devices_supported", []any{nil, 0, -1, 101}},
		{"traffic", func(h PlanHandler) http.HandlerFunc { return h.ChangeTrafficLimit }, "new_traffic_limit_gb", []any{0, -1}},
		{"duration", func(h PlanHandler) http.HandlerFunc { return h.ChangeDuration }, "new_duration_days", []any{nil, 0, -1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, value := range tc.values {
				t.Run(fmt.Sprint(value), func(t *testing.T) {
					mock, handler := setupHandler(t)
					body := map[string]any{"id": uuid.Max()}
					if value != nil {
						body[tc.field] = value
					}
					data, err := json.Marshal(body)
					if err != nil {
						t.Fatal(err)
					}
					w := httptest.NewRecorder()
					tc.method(handler)(w, httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(string(data))))
					assertErrorResponse(t, w, http.StatusBadRequest, "")
					if mock.called {
						t.Error("service called for invalid request")
					}
				})
			}
		})
	}
}

func TestPlanHandler_ChangeNullableFields(t *testing.T) {
	for _, tc := range []struct {
		name, field string
		method      func(PlanHandler) http.HandlerFunc
	}{
		{"description", "new_description", func(h PlanHandler) http.HandlerFunc { return h.ChangeDescription }},
		{"traffic", "new_traffic_limit_gb", func(h PlanHandler) http.HandlerFunc { return h.ChangeTrafficLimit }},
	} {
		for _, explicitNull := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/null=%v", tc.name, explicitNull), func(t *testing.T) {
				mock, handler := setupHandler(t)
				mock.description, mock.traffic = stringPointer("Old description"), intPointer(100)
				body := map[string]any{"id": uuid.Max()}
				if explicitNull {
					body[tc.field] = nil
				}
				data, err := json.Marshal(body)
				if err != nil {
					t.Fatal(err)
				}
				w := httptest.NewRecorder()
				tc.method(handler)(w, httptest.NewRequest(http.MethodPatch, "/api/plan", strings.NewReader(string(data))))
				if w.Code != http.StatusNoContent {
					t.Errorf("expected 204, got %d; body: %s", w.Code, w.Body.String())
				}
				if !mock.called || mock.id != uuid.Max() {
					t.Errorf("unexpected service arguments: %+v", mock)
				}
				if tc.name == "description" && mock.description != nil {
					t.Error("description was not cleared")
				}
				if tc.name == "traffic" && mock.traffic != nil {
					t.Error("traffic limit was not cleared")
				}
			})
		}
	}
}

type failingRequestBody struct{ closed bool }

func (b *failingRequestBody) Read(_ []byte) (int, error) { return 0, io.ErrUnexpectedEOF }
func (b *failingRequestBody) Close() error               { b.closed = true; return nil }

func TestPlanHandler_InvalidJSON(t *testing.T) {
	for _, operation := range []string{"Create", "Get", "ChangeName", "ChangeDescription", "ChangeDevicesSupported", "ChangeTrafficLimit", "ChangeDuration", "ChangeActive", "Delete"} {
		for _, body := range []string{"", "{", `{"id":`, `{"id":"ffffffff-ffff-ffff-ffff-ffffffffffff",}`} {
			t.Run(operation+"/"+body, func(t *testing.T) {
				mock, handler := setupHandler(t)
				methods := map[string]http.HandlerFunc{"Create": handler.Create, "Get": handler.Get, "ChangeName": handler.ChangeName, "ChangeDescription": handler.ChangeDescription, "ChangeDevicesSupported": handler.ChangeDevicesSupported, "ChangeTrafficLimit": handler.ChangeTrafficLimit, "ChangeDuration": handler.ChangeDuration, "ChangeActive": handler.ChangeActive, "Delete": handler.Delete}
				w := httptest.NewRecorder()
				methods[operation](w, httptest.NewRequest(http.MethodPost, "/api/plan", strings.NewReader(body)))
				assertErrorResponse(t, w, http.StatusBadRequest, errors.ErrReadingRequest.Error())
				if mock.called {
					t.Error("service called for invalid request")
				}
			})
		}
	}
}

func TestPlanHandler_ReadError(t *testing.T) {
	for _, operation := range []string{"Create", "Get", "ChangeName", "ChangeDescription", "ChangeDevicesSupported", "ChangeTrafficLimit", "ChangeDuration", "ChangeActive", "Delete"} {
		t.Run(operation, func(t *testing.T) {
			mock, handler := setupHandler(t)
			methods := map[string]http.HandlerFunc{"Create": handler.Create, "Get": handler.Get, "ChangeName": handler.ChangeName, "ChangeDescription": handler.ChangeDescription, "ChangeDevicesSupported": handler.ChangeDevicesSupported, "ChangeTrafficLimit": handler.ChangeTrafficLimit, "ChangeDuration": handler.ChangeDuration, "ChangeActive": handler.ChangeActive, "Delete": handler.Delete}
			body := &failingRequestBody{}
			r := httptest.NewRequest(http.MethodPost, "/api/plan", nil)
			r.Body = body
			w := httptest.NewRecorder()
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
