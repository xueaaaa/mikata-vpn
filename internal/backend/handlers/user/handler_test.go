package user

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

	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/service/user"
)

type userServiceMock struct{}

func (s *userServiceMock) Create(_ context.Context, telegramID int64, _ *string) (uuid.UUID, error) {
	if telegramID == 67 {
		return uuid.Nil(), errors.ErrUserAlreadyExists
	}
	if telegramID == 68 {
		return uuid.Nil(), io.ErrUnexpectedEOF
	}
	return uuid.Max(), nil
}

func (s *userServiceMock) Get(_ context.Context, telegramID int64) (user.User, error) {
	if telegramID == 67 {
		return user.User{}, errors.ErrUserNotFound
	}
	if telegramID == 68 {
		return user.User{}, io.ErrUnexpectedEOF
	}
	return user.User{ID: uuid.Max(), TelegramID: 1, CreatedAt: time.Now()}, nil
}

func (s *userServiceMock) ChangeUsername(_ context.Context, telegramID int64, newUsername string) error {
	if telegramID == 67 {
		return errors.ErrUserNotFound
	}
	if telegramID == 68 {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func (s *userServiceMock) Block(_ context.Context, telegramID int64, blocked bool) error {
	if telegramID == 67 {
		return errors.ErrUserNotFound
	}
	if telegramID == 68 {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func setupHandler(t *testing.T) (*userServiceMock, UserHandler) {
	t.Helper()

	mock := &userServiceMock{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := NewHandler(mock, logger)

	return mock, handler
}

func TestUserHandler_Create(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":10,"username":"alice"}`)
	r := httptest.NewRequest(http.MethodPost, "/api/user", rBody)
	w := httptest.NewRecorder()

	usr.Create(w, r)

	if w.Code != http.StatusCreated {
		t.Errorf("expected %d status code, got %d", http.StatusCreated, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

	expectedResp := CreateUserResponseDTO{
		ID: uuid.Max(),
	}
	var gotResp CreateUserResponseDTO
	if err := json.Unmarshal(w.Body.Bytes(), &gotResp); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}

	if gotResp.ID != expectedResp.ID {
		t.Errorf("expected %s in body, got %q", expectedResp.ID, gotResp.ID)
	}
}

func TestUserHandler_Create_InvalidJSON(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":10,"username":"alice",}`)
	r := httptest.NewRequest(http.MethodPost, "/api/user", rBody)
	w := httptest.NewRecorder()

	usr.Create(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected %d status code, got %d", http.StatusBadRequest, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

	var gotResp errors.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &gotResp); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}

	if gotResp.Message != errors.ErrReadingRequest.Error() {
		t.Errorf("unexpected error message: %q", gotResp.Message)
	}

	if gotResp.Timestamp.IsZero() {
		t.Error("error timestamp is missing")
	}
}

func TestUserHandler_Create_UserAlreadyExists(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":67,"username":"alice"}`)
	r := httptest.NewRequest(http.MethodPost, "/api/user", rBody)
	w := httptest.NewRecorder()

	usr.Create(w, r)

	if w.Code != http.StatusConflict {
		t.Errorf("expected %d status code, got %d", http.StatusConflict, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

	var gotResp errors.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &gotResp); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}

	if gotResp.Message != errors.ErrUserAlreadyExists.Error() {
		t.Errorf("unexpected error message: %q", gotResp.Message)
	}

	if gotResp.Timestamp.IsZero() {
		t.Error("error timestamp is missing")
	}
}

func TestUserHandler_Get(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":10}`)
	r := httptest.NewRequest(http.MethodGet, "/api/user", rBody)
	w := httptest.NewRecorder()

	usr.Get(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("expected %d status code, got %d", http.StatusOK, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

	var gotResp user.User
	if err := json.Unmarshal(w.Body.Bytes(), &gotResp); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}

	expectedResp := user.User{
		ID:         uuid.Max(),
		TelegramID: 1,
	}
	if gotResp.ID != expectedResp.ID || gotResp.TelegramID != expectedResp.TelegramID ||
		gotResp.AccessLevel != expectedResp.AccessLevel || gotResp.Blocked != expectedResp.Blocked {
		t.Errorf("expected user %+v, got %+v", expectedResp, gotResp)
	}
	if gotResp.Username != nil {
		t.Errorf("expected nil username, got %v", gotResp.Username)
	}
	if gotResp.CreatedAt.IsZero() {
		t.Error("user creation timestamp is missing")
	}
}

func TestUserHandler_Get_InvalidJSON(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":10,}`)
	r := httptest.NewRequest(http.MethodGet, "/api/user", rBody)
	w := httptest.NewRecorder()

	usr.Get(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected %d status code, got %d", http.StatusBadRequest, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

	var gotResp errors.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &gotResp); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}

	if gotResp.Message != errors.ErrReadingRequest.Error() {
		t.Errorf("unexpected error message: %q", gotResp.Message)
	}

	if gotResp.Timestamp.IsZero() {
		t.Error("error timestamp is missing")
	}
}

func TestUserHandler_Get_UserNotFound(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":67}`)
	r := httptest.NewRequest(http.MethodGet, "/api/user", rBody)
	w := httptest.NewRecorder()

	usr.Get(w, r)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected %d status code, got %d", http.StatusNotFound, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

	var gotResp errors.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &gotResp); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}

	if gotResp.Message != errors.ErrUserNotFound.Error() {
		t.Errorf("unexpected error message: %q", gotResp.Message)
	}

	if gotResp.Timestamp.IsZero() {
		t.Error("error timestamp is missing")
	}
}

func TestUserHandler_Get_InternalError(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":68}`)
	r := httptest.NewRequest(http.MethodGet, "/api/user", rBody)
	w := httptest.NewRecorder()

	usr.Get(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected %d status code, got %d", http.StatusInternalServerError, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

	var gotResp errors.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &gotResp); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}

	if gotResp.Message != errors.ErrInternalServerError.Error() {
		t.Errorf("unexpected error message: %q", gotResp.Message)
	}

	if gotResp.Timestamp.IsZero() {
		t.Error("error timestamp is missing")
	}

	if strings.Contains(w.Body.String(), io.ErrUnexpectedEOF.Error()) {
		t.Error("response exposes internal error")
	}
}

func TestUserHandler_ChangeUsername(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":10,"new_username":"alice"}`)
	r := httptest.NewRequest(http.MethodPatch, "/api/user/username", rBody)
	w := httptest.NewRecorder()

	usr.ChangeUsername(w, r)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected %d status code, got %d", http.StatusNoContent, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}
}

func TestUserHandler_ChangeUsername_InvalidJSON(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":10,"new_username":"alice",}`)
	r := httptest.NewRequest(http.MethodPatch, "/api/user/username", rBody)
	w := httptest.NewRecorder()

	usr.ChangeUsername(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected %d status code, got %d", http.StatusBadRequest, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

	var gotResp errors.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &gotResp); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}

	if gotResp.Message != errors.ErrReadingRequest.Error() {
		t.Errorf("unexpected error message: %q", gotResp.Message)
	}

	if gotResp.Timestamp.IsZero() {
		t.Error("error timestamp is missing")
	}
}

func TestUserHandler_ChangeUsername_UserNotFound(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":67,"new_username":"alice"}`)
	r := httptest.NewRequest(http.MethodPatch, "/api/user/username", rBody)
	w := httptest.NewRecorder()

	usr.ChangeUsername(w, r)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected %d status code, got %d", http.StatusNotFound, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

	var gotResp errors.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &gotResp); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}

	if gotResp.Message != errors.ErrUserNotFound.Error() {
		t.Errorf("unexpected error message: %q", gotResp.Message)
	}

	if gotResp.Timestamp.IsZero() {
		t.Error("error timestamp is missing")
	}
}

func TestUserHandler_ChangeUsername_InternalError(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":68,"new_username":"alice"}`)
	r := httptest.NewRequest(http.MethodPatch, "/api/user/username", rBody)
	w := httptest.NewRecorder()

	usr.ChangeUsername(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected %d status code, got %d", http.StatusInternalServerError, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

	var gotResp errors.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &gotResp); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}

	if gotResp.Message != errors.ErrInternalServerError.Error() {
		t.Errorf("unexpected error message: %q", gotResp.Message)
	}

	if gotResp.Timestamp.IsZero() {
		t.Error("error timestamp is missing")
	}

	if strings.Contains(w.Body.String(), io.ErrUnexpectedEOF.Error()) {
		t.Error("response exposes internal error")
	}
}

func TestUserHandler_Block(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":10,"blocked":true}`)
	r := httptest.NewRequest(http.MethodPatch, "/api/user/block", rBody)
	w := httptest.NewRecorder()

	usr.Block(w, r)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected %d status code, got %d", http.StatusNoContent, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}
}

func TestUserHandler_Block_InvalidJSON(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":10,"blocked":true,}`)
	r := httptest.NewRequest(http.MethodPatch, "/api/user/block", rBody)
	w := httptest.NewRecorder()

	usr.Block(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected %d status code, got %d", http.StatusBadRequest, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

	var gotResp errors.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &gotResp); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}

	if gotResp.Message != errors.ErrReadingRequest.Error() {
		t.Errorf("unexpected error message: %q", gotResp.Message)
	}

	if gotResp.Timestamp.IsZero() {
		t.Error("error timestamp is missing")
	}
}

func TestUserHandler_Block_UserNotFound(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":67,"blocked":true}`)
	r := httptest.NewRequest(http.MethodPatch, "/api/user/block", rBody)
	w := httptest.NewRecorder()

	usr.Block(w, r)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected %d status code, got %d", http.StatusNotFound, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

	var gotResp errors.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &gotResp); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}

	if gotResp.Message != errors.ErrUserNotFound.Error() {
		t.Errorf("unexpected error message: %q", gotResp.Message)
	}

	if gotResp.Timestamp.IsZero() {
		t.Error("error timestamp is missing")
	}
}

func TestUserHandler_Block_InternalError(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":68,"blocked":true}`)
	r := httptest.NewRequest(http.MethodPatch, "/api/user/block", rBody)
	w := httptest.NewRecorder()

	usr.Block(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected %d status code, got %d", http.StatusInternalServerError, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}

	var gotResp errors.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &gotResp); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}

	if gotResp.Message != errors.ErrInternalServerError.Error() {
		t.Errorf("unexpected error message: %q", gotResp.Message)
	}

	if gotResp.Timestamp.IsZero() {
		t.Error("error timestamp is missing")
	}

	if strings.Contains(w.Body.String(), io.ErrUnexpectedEOF.Error()) {
		t.Error("response exposes internal error")
	}
}

func TestUserHandler_Block_Unblock(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":10,"blocked":false}`)
	r := httptest.NewRequest(http.MethodPatch, "/api/user/block", rBody)
	w := httptest.NewRecorder()

	usr.Block(w, r)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected %d status code, got %d", http.StatusNoContent, w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}
}

func TestUserHandler_Create_InternalError(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":68,"username":"alice"}`)
	r := httptest.NewRequest(http.MethodPost, "/api/user", rBody)
	w := httptest.NewRecorder()

	usr.Create(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("expected %d status code, got %d", http.StatusInternalServerError, w.Code)
	}
	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}
	var gotResp errors.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &gotResp); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}
	if gotResp.Message != errors.ErrInternalServerError.Error() {
		t.Errorf("unexpected error message: %q", gotResp.Message)
	}
	if gotResp.Timestamp.IsZero() {
		t.Error("error timestamp is missing")
	}
	if strings.Contains(w.Body.String(), io.ErrUnexpectedEOF.Error()) {
		t.Error("response exposes internal error")
	}
}

func TestUserHandler_Create_WithoutUsername(t *testing.T) {
	_, usr := setupHandler(t)

	rBody := strings.NewReader(`{"telegram_id":10}`)
	r := httptest.NewRequest(http.MethodPost, "/api/user", rBody)
	w := httptest.NewRecorder()

	usr.Create(w, r)

	if w.Code != http.StatusCreated {
		t.Errorf("expected %d status code, got %d", http.StatusCreated, w.Code)
	}
	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("wrong Content-Type: %s", contentType)
	}
	var gotResp CreateUserResponseDTO
	if err := json.Unmarshal(w.Body.Bytes(), &gotResp); err != nil {
		t.Fatalf("decode response: %v; body: %s", err, w.Body.String())
	}
	if gotResp.ID != uuid.Max() {
		t.Errorf("expected ID %v, got %v", uuid.Max(), gotResp.ID)
	}
}
