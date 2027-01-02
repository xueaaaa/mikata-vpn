package api_client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/mymmrac/telego"
	appErrors "github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/remnawave"
	"github.com/xueaaaa/mikata-vpn/internal/repository/plan"
	"github.com/xueaaaa/mikata-vpn/internal/repository/subscription"
	"github.com/xueaaaa/mikata-vpn/internal/repository/user"
)

const activeTrial = `{"name":"Trial","duration_days":3,"traffic_limit_gb":5,"devices_supported":1,"is_active":true}`

func trialBackend(t *testing.T, create http.HandlerFunc) (*APIClient, uuid.UUID) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"response":{"accessToken":"admin"}}`)
	})
	mux.HandleFunc("GET /api/tokens", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"response":{"tokens":[]}}`)
	})
	mux.HandleFunc("POST /api/tokens", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"response":{"token":"test","expireAt":"2099-01-01T00:00:00Z"}}`)
	})
	mux.HandleFunc("POST /api/users", create)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	client, providerID := testBackend(t, "", server.URL)
	for _, id := range []int64{42, 43} {
		if err := client.CreateUser(telego.User{ID: id}); err != nil {
			t.Fatal(err)
		}
	}
	return client, providerID
}

func checkTrialUsed(t *testing.T, client *APIClient, id int64, want bool) {
	t.Helper()
	if used, err := client.UserUsedTrial(id); err != nil || used != want {
		t.Fatalf("user %d: used=%t, want %t, err=%v", id, used, want, err)
	}
}

func TestTrialActivation(t *testing.T) {
	var calls atomic.Int32
	var expiry atomic.Value
	client, providerID := trialBackend(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var data remnawave.CreateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if data.TelegramID != 42 || data.HWIDDeviceLimit != 1 || data.TrafficLimitBytes != 5<<30 {
			t.Errorf("unexpected trial settings: %+v", data)
		}
		expiry.Store(data.ExpireAt)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"response":{"id":7,"subscriptionUrl":"https://vpn.test/trial"}}`)
	})
	request(t, client, 1, "POST", "plan/trial", activeTrial, 201)
	checkTrialUsed(t, client, 42, false)
	p, err := client.GetTrialPlan(42)
	if err != nil || !p.IsTrial || !p.IsActive || p.Duration != 72*time.Hour {
		t.Fatalf("trial plan: %+v, %v", p, err)
	}
	before := time.Now().AddDate(0, 0, 3)
	id, err := client.CreateTrial(42)
	if err != nil || id == uuid.Nil() {
		t.Fatalf("activate trial: %v, %v", id, err)
	}
	after := time.Now().AddDate(0, 0, 3)
	sub, err := client.GetSubscription(42, id)
	if err != nil || sub.ID != id || sub.PlanID != p.ID || sub.URL == nil || *sub.URL != "https://vpn.test/trial" {
		t.Fatalf("trial subscription: %+v, %v", sub, err)
	}
	expires, ok := expiry.Load().(time.Time)
	if !ok || expires.Before(before) || expires.After(after) || sub.ExpiresAt == nil ||
		sub.ExpiresAt.Sub(expires).Abs() >= time.Microsecond {
		t.Fatalf("expiration mismatch: Remnawave=%v, PostgreSQL=%v", expires, sub.ExpiresAt)
	}
	checkTrialUsed(t, client, 42, true)
	checkTrialUsed(t, client, 43, false)
	request(t, client, 43, "GET", "subscription", fmt.Sprintf(`{"id":"%s"}`, id), 404)
	request(t, client, 42, "POST", "subscription/trial", "", 409)
	if calls.Load() != 1 {
		t.Fatalf("expected one Remnawave creation, got %d", calls.Load())
	}
	subs, err := client.GetAllSubscriptions(42)
	if err != nil || len(subs) != 1 || subs[0].ID != id {
		t.Fatalf("subscriptions after repeated activation: %+v, %v", subs, err)
	}

	// Even a configured price must not make trial plans purchasable or renewable.
	option := fmt.Sprintf(`{"plan_id":"%s","payment_provider_id":"%s","currency":"RUB","is_active":true,"price":150}`, p.ID, providerID)
	request(t, client, 1, "POST", "plan-payment-provider", option, 201)
	request(t, client, 42, "POST", "order", fmt.Sprintf(`{"plan_id":"%s","payment_provider_id":"%s"}`, p.ID, providerID), 422)
	request(t, client, 42, "POST", "subscription/renew", fmt.Sprintf(`{"id":"%s","payment_provider_id":"%s"}`, id, providerID), 422)
}

func TestTrialAvailability(t *testing.T) {
	client, _ := trialBackend(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("unavailable trial reached Remnawave")
		w.WriteHeader(http.StatusInternalServerError)
	})
	request(t, client, 0, "POST", "subscription/trial", "", 401)
	request(t, client, 42, "POST", "plan/trial", activeTrial, 403)
	request(t, client, 42, "GET", "plan/trial/all", "", 403)
	request(t, client, 42, "GET", "plan/trial", "", 404)
	request(t, client, 42, "POST", "subscription/trial", "", 404)
	request(t, client, 1, "POST", "plan/trial", activeTrial, 201)
	request(t, client, 1, "POST", "plan/trial", activeTrial, 409)
	p, err := client.GetTrialPlan(42)
	if err != nil {
		t.Fatal(err)
	}
	if plans, err := client.GetPlans(42); err != nil || len(plans) != 0 {
		t.Fatalf("paid plans: %+v, %v", plans, err)
	}
	request(t, client, 1, "PATCH", "user/block", `{"telegram_id":43,"blocked":true}`, 204)
	request(t, client, 43, "POST", "subscription/trial", "", 403)
	request(t, client, 1, "PATCH", "plan/active", fmt.Sprintf(`{"id":"%s","is_active":false}`, p.ID), 204)
	request(t, client, 42, "GET", "plan/trial", "", 404)
	request(t, client, 42, "POST", "subscription/trial", "", 404)
	checkTrialUsed(t, client, 42, false)
	request(t, client, 1, "POST", "plan/trial", activeTrial, 201)
	request(t, client, 1, "PATCH", "plan/active", fmt.Sprintf(`{"id":"%s","is_active":true}`, p.ID), 409)
}

func TestTrialRetryAfterRemnawaveFailure(t *testing.T) {
	var attempts atomic.Int32
	client, _ := trialBackend(t, func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprint(w, `{"message":"temporarily unavailable"}`)
			return
		}
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"response":{"id":8,"subscriptionUrl":"https://vpn.test/retry"}}`)
	})
	request(t, client, 1, "POST", "plan/trial", activeTrial, 201)
	request(t, client, 42, "POST", "subscription/trial", "", 500)
	checkTrialUsed(t, client, 42, false)
	if subs, err := client.GetAllSubscriptions(42); err != nil || len(subs) != 0 {
		t.Fatalf("subscriptions after failure: %+v, %v", subs, err)
	}
	if _, err := client.CreateTrial(42); err != nil {
		t.Fatal(err)
	}
	checkTrialUsed(t, client, 42, true)
}

func TestConcurrentTrialInsertsAreAtomic(t *testing.T) {
	pool := testPostgres(t)
	ctx := t.Context()
	userID, err := user.NewRepository(pool).Create(ctx, 42, nil)
	if err != nil {
		t.Fatal(err)
	}
	planID, err := plan.NewRepository(pool).CreateTrial(ctx, "Trial", nil, 1, nil, 3, true)
	if err != nil {
		t.Fatal(err)
	}
	subs := subscription.NewRepository(pool)
	start := make(chan struct{})
	results := make(chan error, 2)
	for i := 1; i <= 2; i++ {
		go func() {
			<-start
			_, err := subs.CreateTrial(ctx, userID, planID, i, fmt.Sprintf("https://vpn.test/%d", i), time.Now().AddDate(0, 0, 3))
			results <- err
		}()
	}
	close(start)
	a, b := <-results, <-results
	if !((a == nil && errors.Is(b, appErrors.ErrTrialAlreadyUsed)) || (b == nil && errors.Is(a, appErrors.ErrTrialAlreadyUsed))) {
		t.Fatalf("expected one success and one conflict, got %v and %v", a, b)
	}
	items, err := subs.GetForUser(ctx, userID)
	if err != nil || len(items) != 1 {
		t.Fatalf("expected rollback of duplicate subscription: %+v, %v", items, err)
	}
	var linked uuid.UUID
	if err := pool.QueryRow(ctx, "SELECT subscription_id FROM trials WHERE user_id = $1", userID).Scan(&linked); err != nil || linked != items[0].ID {
		t.Fatalf("trial linked to %v, want %v, err=%v", linked, items[0].ID, err)
	}
}
