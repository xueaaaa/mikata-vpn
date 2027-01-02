package api_client

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xueaaaa/mikata-vpn/internal/backend"
	notificationHandler "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/notification"
	orderHandler "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/order"
	payment_providerHandler "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/payment_provider"
	planHandler "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan"
	plan_payment_providerHandler "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan_payment_provider"
	subscriptionHandler "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/subscription"
	userHandler "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/user"
	"github.com/xueaaaa/mikata-vpn/internal/config"
	"github.com/xueaaaa/mikata-vpn/internal/payment_gateway"
	"github.com/xueaaaa/mikata-vpn/internal/payment_gateway/platega"
	"github.com/xueaaaa/mikata-vpn/internal/remnawave"
	"github.com/xueaaaa/mikata-vpn/internal/repository/notification"
	"github.com/xueaaaa/mikata-vpn/internal/repository/order"
	"github.com/xueaaaa/mikata-vpn/internal/repository/payment"
	"github.com/xueaaaa/mikata-vpn/internal/repository/payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/repository/plan"
	"github.com/xueaaaa/mikata-vpn/internal/repository/plan_payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/repository/subscription"
	"github.com/xueaaaa/mikata-vpn/internal/repository/user"
	notificationService "github.com/xueaaaa/mikata-vpn/internal/service/notification"
	orderService "github.com/xueaaaa/mikata-vpn/internal/service/order"
	paymentService "github.com/xueaaaa/mikata-vpn/internal/service/payment"
	payment_providerService "github.com/xueaaaa/mikata-vpn/internal/service/payment_provider"
	planService "github.com/xueaaaa/mikata-vpn/internal/service/plan"
	plan_payment_providerService "github.com/xueaaaa/mikata-vpn/internal/service/plan_payment_provider"
	subscriptionService "github.com/xueaaaa/mikata-vpn/internal/service/subscription"
	userService "github.com/xueaaaa/mikata-vpn/internal/service/user"
)

func testPostgres(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to run integration tests with PostgreSQL 18")
	}

	ctx := t.Context()
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("test_%d", time.Now().UnixNano())
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err = pool.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})

	files, err := filepath.Glob("../../../migrations/*.up.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("load migrations: %v", err)
	}
	for _, file := range files {
		sql, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = pool.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
	}
	return pool
}

func testBackend(t *testing.T, gatewayURL, remnawaveURL string) (*APIClient, uuid.UUID) {
	t.Helper()
	pool := testPostgres(t)
	var cfg config.Config
	var remnawaveClient *remnawave.Client
	if remnawaveURL != "" {
		t.Chdir(t.TempDir())
		if err := os.WriteFile(".env", nil, 0600); err != nil {
			t.Fatal(err)
		}
		cfg.Remnawave.URL = remnawaveURL
		var err error
		remnawaveClient, err = remnawave.NewClient(5*time.Second, cfg)
		if err != nil {
			t.Fatal(err)
		}
	}
	orders := order.NewRepository(pool)
	planRepo := plan.NewRepository(pool)
	userRepo := user.NewRepository(pool)
	notifications := notificationService.NewService(notification.NewRepository(pool))
	subs := subscriptionService.NewService(
		notifications, subscription.NewRepository(pool), orders, planRepo, userRepo, remnawaveClient,
	)
	users := userService.NewService(userRepo, subs)
	providers := payment_providerService.NewService(payment_provider.NewRepository(pool))
	plans := planService.NewService(planRepo)
	options := plan_payment_providerService.NewService(plan_payment_provider.NewRepository(pool))
	registry := payment_gateway.NewRegistry(providers)
	payments := paymentService.NewService(payment.NewRepository(pool), subs, registry)

	cfg.Platega.MerchantID = "merchant"
	cfg.Platega.Secret = "secret"
	gateway := platega.NewGateway(cfg)
	logger := slog.Default()
	gateway.Init(logger, gatewayURL, 5*time.Second)
	providerID, err := registry.Register("platega", "Platega", true, gateway)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = users.CreateAdmin(t.Context(), 1, nil); err != nil {
		t.Fatal(err)
	}

	v := validator.New(validator.WithRequiredStructEnabled())
	router := backend.NewRouter(
		userHandler.NewHandler(users, v, logger),
		users,
		payment_providerHandler.NewHandler(providers, v, logger),
		planHandler.NewHandler(plans, v, logger),
		plan_payment_providerHandler.NewHandler(options, v, logger),
		orderHandler.NewHandler(orderService.NewService(orders), payments, registry, v, logger),
		subscriptionHandler.NewHandler(subs, v, logger),
		notificationHandler.NewHandler(notifications, v, logger),
	)
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)
	client := NewAPIClient(5 * time.Second)
	client.baseURL = server.URL
	return client, providerID
}

func request(t *testing.T, client *APIClient, telegramID int64, method, path, body string, status int) {
	t.Helper()
	req, err := http.NewRequest(method, client.baseURL+"/api/"+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if telegramID != 0 {
		client.interceptUserTelegramID(req, telegramID)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.httpClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != status {
		t.Fatalf("%s %s: expected %d, got %d: %s", method, path, status, resp.StatusCode, data)
	}

}
