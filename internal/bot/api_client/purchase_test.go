package api_client

import (
	"fmt"
	"testing"
	"time"
	"uuid"

	"github.com/mymmrac/telego"
)

func TestUserAccess(t *testing.T) {
	client, _ := testBackend(t, "", "")
	user := telego.User{ID: 42, Username: "test"}
	for range 2 {
		if err := client.CreateUser(user); err != nil {
			t.Fatal(err)
		}
	}
	request(t, client, 0, "GET", "plan/all", "", 401)
	request(t, client, 42, "GET", "plan/all", "", 200)
	request(t, client, 42, "POST", "plan", "{}", 403)
	request(t, client, 1, "POST", "plan", "{}", 400)
	request(t, client, 1, "PATCH", "user/block", `{"telegram_id":42,"blocked":true}`, 204)
	request(t, client, 42, "GET", "plan/all", "", 403)
	request(t, client, 1, "PATCH", "user/block", `{"telegram_id":42,"blocked":false}`, 204)
	request(t, client, 42, "GET", "plan/all", "", 200)
}

func createPlan(t *testing.T, client *APIClient, providerID uuid.UUID) uuid.UUID {
	t.Helper()
	plan := `{"name":"Monthly","duration_days":30,"traffic_limit_gb":10,"devices_supported":2,"is_active":true}`
	request(t, client, 1, "POST", "plan", plan, 201)
	plans, err := client.GetPlans(42)
	if err != nil || len(plans) != 1 || plans[0].Duration != 30*24*time.Hour {
		t.Fatalf("get plans: %v, %v", plans, err)
	}
	id := plans[0].ID
	option := fmt.Sprintf(`{"plan_id":"%s","payment_provider_id":"%s","currency":"RUB","is_active":true,"price":`, id, providerID)
	request(t, client, 1, "POST", "plan-payment-provider", option+"0}", 400)
	request(t, client, 1, "POST", "plan-payment-provider", option+"150}", 201)
	return id
}

func TestOrderAccess(t *testing.T) {
	client, providerID := testBackend(t, "", "")
	for _, id := range []int64{42, 43} {
		if err := client.CreateUser(telego.User{ID: id}); err != nil {
			t.Fatal(err)
		}
	}
	planID := createPlan(t, client, providerID)
	id, err := client.CreateOrder(42, providerID, planID)
	if err != nil {
		t.Fatal(err)
	}
	request(t, client, 43, "GET", "order", fmt.Sprintf(`{"id":"%s"}`, id), 404)
	request(t, client, 43, "POST", "order/pay", fmt.Sprintf(`{"order_id":"%s"}`, id), 404)

	request(t, client, 1, "PATCH", "plan/active", fmt.Sprintf(`{"id":"%s","is_active":false}`, planID), 204)
	body := fmt.Sprintf(`{"plan_id":"%s","payment_provider_id":"%s"}`, planID, providerID)
	request(t, client, 42, "POST", "order", body, 422)
}
