package api_client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"
)

func TestBlockUser(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/user/block" || r.Method != http.MethodPatch || r.Header.Get("X-Telegram-ID") != "42" {
			t.Error("unexpected request")
		}
		var body struct {
			TelegramID int64 `json:"telegram_id"`
			Blocked    *bool `json:"blocked"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.TelegramID != 73 || body.Blocked == nil || *body.Blocked {
			t.Errorf("invalid body: %+v", body)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	client := NewAPIClient(time.Second)
	client.baseURL = server.URL
	if err := client.BlockUser(42, 73, false); err != nil {
		t.Fatal(err)
	}
}

func TestCreatePlan(t *testing.T) {
	id, err := uuid.Parse("11111111-1111-4111-8111-111111111111")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/plan/" || r.Method != http.MethodPost || r.Header.Get("X-Telegram-ID") != "42" {
			t.Error("unexpected request")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["traffic_limit_gb"] != nil || body["is_active"] != false || body["duration_days"] != float64(30) {
			t.Errorf("invalid body: %+v", body)
		}
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(map[string]uuid.UUID{"id": id}); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	client := NewAPIClient(time.Second)
	client.baseURL = server.URL
	got, err := client.CreatePlan(42, "Test", nil, 2, nil, 30, false)
	if err != nil || got != id {
		t.Fatalf("got %v, %v", got, err)
	}
}
