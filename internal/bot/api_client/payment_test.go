package api_client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/mymmrac/telego"
	"github.com/xueaaaa/mikata-vpn/internal/remnawave"
	"github.com/xueaaaa/mikata-vpn/internal/service/notification"
	"github.com/xueaaaa/mikata-vpn/internal/service/order"
)

func testPlatega(t *testing.T) string {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v2/transaction/process", func(w http.ResponseWriter, r *http.Request) {
		var data struct {
			Description    string
			PaymentDetails struct {
				Amount   json.Number
				Currency string
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			t.Error(err)
			return
		}
		if data.PaymentDetails.Amount.String() != "150" || data.PaymentDetails.Currency != "RUB" {
			t.Errorf("unexpected price: %+v", data.PaymentDetails)
		}
		fmt.Fprintf(w, `{"transactionId":"%s","redirect":"https://pay.test/%s"}`, data.Description, data.Description)
	})
	mux.HandleFunc("GET /transaction/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-MerchantId") != "merchant" || r.Header.Get("X-Secret") != "secret" {
			t.Error("missing payment credentials")
		}
		fmt.Fprintf(w, `{"id":"%s","status":"CONFIRMED","paymentDetails":{"amount":150,"currency":"RUB"}}`, r.PathValue("id"))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server.URL
}

func testRemnawave(t *testing.T) string {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"response":{"accessToken":"admin"}}`)
	})
	mux.HandleFunc("GET /api/tokens", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"response":{"tokens":[]}}`)
	})
	mux.HandleFunc("POST /api/tokens", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(201)
		fmt.Fprint(w, `{"response":{"token":"test","expireAt":"2099-01-01T00:00:00Z"}}`)
	})
	mux.HandleFunc("POST /api/users", func(w http.ResponseWriter, r *http.Request) {
		var data remnawave.CreateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			t.Error(err)
			return
		}
		if data.TelegramID != 42 || data.HWIDDeviceLimit != 2 || data.TrafficLimitBytes != 10<<30 {
			t.Errorf("unexpected user: %+v", data)
		}
		w.WriteHeader(201)
		fmt.Fprint(w, `{"response":{"id":7,"subscriptionUrl":"https://vpn.test/sub"}}`)
	})

	var attempts atomic.Int32
	mux.HandleFunc("PATCH /api/users", func(w http.ResponseWriter, r *http.Request) {
		var data remnawave.UpdateExpirationRequest
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil || data.ID != 7 || data.ExpireAt.IsZero() {
			t.Errorf("unexpected renewal: %+v, %v", data, err)
		}
		if attempts.Add(1) == 1 {
			w.WriteHeader(503)
			fmt.Fprint(w, `{"message":"temporarily unavailable"}`)
		}
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server.URL
}

func pay(t *testing.T, client *APIClient, id uuid.UUID, renewal bool) {
	t.Helper()
	url, err := client.CreatePayment(42, id)
	if err != nil {
		t.Fatal(err)
	}
	again, err := client.CreatePayment(42, id)
	if err != nil || url != again {
		t.Fatalf("repeat payment: %s, %s, %v", url, again, err)
	}
	externalID, ok := strings.CutPrefix(url, "https://pay.test/")
	if !ok {
		t.Fatalf("unexpected payment url: %s", url)
	}
	path := "webhooks/payments/platega"
	body := fmt.Sprintf(`{"id":"%s","status":"CONFIRMED","currency":"RUB","amount":150}`, externalID)
	webhook := func(secret, data string, status int) {
		t.Helper()
		req, err := http.NewRequest("POST", client.baseURL+"/api/"+path, strings.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-MerchantId", "merchant")
		req.Header.Set("X-Secret", secret)
		resp, err := client.httpClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != status {
			t.Fatalf("webhook: expected %d, got %d", status, resp.StatusCode)
		}
	}
	webhook("wrong", body, 400)
	webhook("secret", strings.Replace(body, "150}", "1}", 1), 400)
	o, err := client.GetOrder(42, id)
	if err != nil || o.Status != order.OrderPending {
		t.Fatalf("expected pending order: %+v, %v", o, err)
	}
	if renewal {
		// Remnawave fails once after the new expiration has already been saved.
		webhook("secret", body, 500)
	}
	webhook("secret", body, 200)
	webhook("secret", body, 200)
	o, err = client.GetOrder(42, id)
	if err != nil || o.Status != order.OrderPaid || o.PaidAt == nil {
		t.Fatalf("expected paid order: %+v, %v", o, err)
	}
}

func TestPurchaseAndRenewal(t *testing.T) {
	client, providerID := testBackend(t, testPlatega(t), testRemnawave(t))
	if err := client.CreateUser(telego.User{ID: 42}); err != nil {
		t.Fatal(err)
	}
	planID := createPlan(t, client, providerID)
	id, err := client.CreateOrder(42, providerID, planID)
	if err != nil {
		t.Fatal(err)
	}
	pay(t, client, id, false)
	sub, err := client.GetSubscriptionByOrder(42, id)
	if err != nil || sub.URL == nil || *sub.URL != "https://vpn.test/sub" || sub.ExpiresAt == nil {
		t.Fatalf("get subscription: %+v, %v", sub, err)
	}

	messages, err := client.GetUnsent(1)
	if err != nil || len(messages) != 1 {
		t.Fatalf("get notifications: %+v, %v", messages, err)
	}
	msg := messages[0]
	if msg.Type != notification.SubscriptionProcessed || msg.Message != id.String() || len(msg.Recipients) != 1 || msg.Recipients[0].TelegramID != 42 {
		t.Fatalf("unexpected notification: %+v", msg)
	}
	if err = client.MarkSent(1, msg.ID, sub.UserID); err != nil {
		t.Fatal(err)
	}
	if messages, err = client.GetUnsent(1); err != nil || len(messages) != 0 {
		t.Fatalf("notifications after delivery: %+v, %v", messages, err)
	}

	renewalID, err := client.CreateRenewalOrder(42, sub.ID, providerID)
	if err != nil {
		t.Fatal(err)
	}
	pay(t, client, renewalID, true)
	subs, err := client.GetAllSubscriptions(42)
	if err != nil || len(subs) != 1 || subs[0].ID != sub.ID || subs[0].ExpiresAt == nil || !subs[0].ExpiresAt.Equal(sub.ExpiresAt.Add(30*24*time.Hour)) {
		t.Fatalf("subscriptions after renewal: %+v, %v", subs, err)
	}
}
