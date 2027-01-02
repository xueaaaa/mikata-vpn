package api_client

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
	"uuid"

	"github.com/go-playground/validator/v10"
	"github.com/xueaaaa/mikata-vpn/internal/backend"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/notification"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/order"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan_payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/subscription"
	userHandler "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/user"
	repo "github.com/xueaaaa/mikata-vpn/internal/repository/plan"
	service "github.com/xueaaaa/mikata-vpn/internal/service/plan"
	"github.com/xueaaaa/mikata-vpn/internal/service/user"
)

type trialUsers struct{ user.UserService }

func (trialUsers) Get(_ context.Context, id int64) (user.User, error) {
	u := user.User{TelegramID: id}
	if id == 42 {
		u.AccessLevel = user.Admin
	}
	return u, nil
}

type trialPlans struct {
	repo.PlanRepository
	items []repo.Plan
}

func (p *trialPlans) GetAllTrials(context.Context) ([]repo.Plan, error) {
	return p.items, nil
}

func (p *trialPlans) CreateTrial(_ context.Context, name string, desc *string, devices int, traffic *int, days int, active bool) (uuid.UUID, error) {
	id := uuid.New()
	p.items = append(p.items, repo.Plan{
		ID: id, Name: name, Description: desc, DevicesSupported: devices, TrafficLimitGB: traffic,
		DurationDays: days, IsActive: active, IsTrial: true,
	})
	return id, nil
}

func TestTrialPlans(t *testing.T) {
	users := trialUsers{}
	plans := &trialPlans{items: []repo.Plan{{ID: uuid.New(), IsTrial: true, IsActive: true}}}
	v, log := validator.New(), slog.Default()
	router := backend.NewRouter(
		userHandler.NewHandler(users, v, log), users,
		payment_provider.NewHandler(nil, v, log),
		plan.NewHandler(service.NewService(plans), v, log),
		plan_payment_provider.NewHandler(nil, v, log),
		order.NewHandler(nil, nil, nil, v, log),
		subscription.NewHandler(nil, v, log),
		notification.NewHandler(nil, v, log),
	)
	server := httptest.NewServer(router)
	defer server.Close()
	client := NewAPIClient(5 * time.Second)
	client.baseURL = server.URL
	if _, err := client.GetAllTrials(43); !errors.Is(err, ResponseError{StatusCode: http.StatusForbidden}) {
		t.Fatalf("non-admin access: %v", err)
	}
	traffic := 5
	id, err := client.CreateTrial(42, "Пробный", nil, 1, &traffic, 3)
	if err != nil {
		t.Fatal(err)
	}
	items, err := client.GetAllTrials(42)
	if err != nil || len(items) != 2 || !items[0].IsActive || !items[0].IsTrial {
		t.Fatalf("trial list: %+v, %v", items, err)
	}
	got := items[1]
	if got.ID != id || !got.IsTrial || got.IsActive || got.Duration != 72*time.Hour ||
		got.DevicesSupported != 1 || got.TrafficLimitGB == nil || *got.TrafficLimitGB != traffic {
		t.Fatalf("created trial: %+v", got)
	}
}
