package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/xueaaaa/mikata-vpn/internal/backend"
	notification3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/notification"
	order3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/order"
	payment_provider3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/payment_provider"
	plan3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan"
	plan_payment_provider3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan_payment_provider"
	subscription3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/subscription"
	user3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/user"
	"github.com/xueaaaa/mikata-vpn/internal/config"
	"github.com/xueaaaa/mikata-vpn/internal/payment_gateway"
	"github.com/xueaaaa/mikata-vpn/internal/payment_gateway/mock"
	"github.com/xueaaaa/mikata-vpn/internal/payment_gateway/platega"
	"github.com/xueaaaa/mikata-vpn/internal/payment_gateway/yookassa"
	"github.com/xueaaaa/mikata-vpn/internal/remnawave"
	"github.com/xueaaaa/mikata-vpn/internal/repository"
	"github.com/xueaaaa/mikata-vpn/internal/repository/notification"
	"github.com/xueaaaa/mikata-vpn/internal/repository/order"
	"github.com/xueaaaa/mikata-vpn/internal/repository/payment"
	"github.com/xueaaaa/mikata-vpn/internal/repository/payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/repository/plan"
	"github.com/xueaaaa/mikata-vpn/internal/repository/plan_payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/repository/subscription"
	"github.com/xueaaaa/mikata-vpn/internal/repository/user"
	notification2 "github.com/xueaaaa/mikata-vpn/internal/service/notification"
	order2 "github.com/xueaaaa/mikata-vpn/internal/service/order"
	payment2 "github.com/xueaaaa/mikata-vpn/internal/service/payment"
	payment_provider2 "github.com/xueaaaa/mikata-vpn/internal/service/payment_provider"
	plan2 "github.com/xueaaaa/mikata-vpn/internal/service/plan"
	plan_payment_provider2 "github.com/xueaaaa/mikata-vpn/internal/service/plan_payment_provider"
	subscription2 "github.com/xueaaaa/mikata-vpn/internal/service/subscription"
	user2 "github.com/xueaaaa/mikata-vpn/internal/service/user"
)

// @title Mikata VPN API
// @version 1.0
// @description REST API for Mikata VPN.
// @BasePath /api
// @securityDefinitions.apikey TelegramAuth
// @in header
// @name X-Telegram-ID
func main() {
	ctx := context.Background()

	// Loading config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("error occurred: %s", err)
	}

	// Creating Postgres connection pool
	pool, err := repository.NewPostgres(ctx, cfg)
	if err != nil {
		log.Fatalf("error occurred: %s", err)
	}

	// Creating validator
	vldtor := validator.New(validator.WithRequiredStructEnabled())

	// Creating logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// Creating Remnawave API Client
	remnawaveClient, err := remnawave.NewClient(5*time.Second, cfg)
	if err != nil {
		log.Fatalf("error occurred: %s", err)
	}

	// Registering repositories
	userRepo := user.NewRepository(pool)
	ppRepo := payment_provider.NewRepository(pool)
	planRepo := plan.NewRepository(pool)
	pppRepo := plan_payment_provider.NewRepository(pool)
	orderRepo := order.NewRepository(pool)
	paymentRepo := payment.NewRepository(pool)
	subscriptionRepo := subscription.NewRepository(pool)
	notificationRepo := notification.NewRepository(pool)

	// Registering services
	ppService := payment_provider2.NewService(ppRepo)
	registry := payment_gateway.NewRegistry(ppService)
	planService := plan2.NewService(planRepo)
	pppService := plan_payment_provider2.NewService(pppRepo)
	orderService := order2.NewService(orderRepo)
	notificationService := notification2.NewService(notificationRepo)
	subscriptionService := subscription2.NewService(
		notificationService,
		subscriptionRepo,
		orderRepo,
		planRepo,
		userRepo,
		remnawaveClient,
	)
	userService := user2.NewService(userRepo, subscriptionService)
	paymentService := payment2.NewService(paymentRepo, subscriptionService, registry)

	// Registering handlers
	userHandler := user3.NewHandler(userService, vldtor, logger)
	ppHandler := payment_provider3.NewHandler(ppService, vldtor, logger)
	planHandler := plan3.NewHandler(planService, vldtor, logger)
	pppHandler := plan_payment_provider3.NewHandler(pppService, vldtor, logger)
	orderHandler := order3.NewHandler(orderService, paymentService, registry, vldtor, logger)
	subscriptionHandler := subscription3.NewHandler(subscriptionService, vldtor, logger)
	notificationHandler := notification3.NewHandler(notificationService, vldtor, logger)

	// Registering gateways
	mockGateway := &mock.MockGateway{}
	mockGateway.Init(logger, "https://mockgateway.com/api/base/rukassa-hr4odh", 5*time.Second)
	plategaGateway := platega.NewGateway(cfg)
	plategaGateway.Init(logger, "https://api.payplatform.cc", 5*time.Second)
	yookassaGateway := yookassa.NewGateway(cfg)
	yookassaGateway.Init(logger, "https://api.yookassa.ru/v3", 5*time.Second)

	// Adding gateways to registry
	_, err = registry.Register(
		"mock",
		"mock",
		false,
		mockGateway,
	)
	if err != nil {
		log.Fatalf("error occurred: %s", err)
	}
	_, err = registry.Register(
		"platega",
		"Platega",
		false,
		plategaGateway,
	)
	if err != nil {
		log.Fatalf("error occurred: %s", err)
	}
	_, err = registry.Register(
		"yookassa",
		"Юкасса",
		false,
		yookassaGateway,
	)
	if err != nil {
		log.Fatalf("error occurred: %s", err)
	}

	// Creating admin account from environment
	_, err = userService.CreateAdmin(ctx, cfg.DefaultAdmin.TelegramID, cfg.DefaultAdmin.Username)
	if err != nil {
		log.Fatalf("error occurred: %s", err)
	}

	for _, t := range cfg.TelegramBot.NoticeTimes {
		go subscriptionService.MonitorExpiring(ctx, t)
	}
	go subscriptionService.MonitorExpired(ctx)
	go subscriptionService.MonitorUnfulfilled(ctx)

	// Creating a server
	server := backend.NewServer(
		cfg.Server.Addr,
		userHandler,
		userService,
		ppHandler,
		planHandler,
		pppHandler,
		orderHandler,
		subscriptionHandler,
		notificationHandler,
		cfg.Server.ReadHeaderTimeout,
		cfg.Server.ReadTimeout,
		cfg.Server.WriteTimeout,
		cfg.Server.IdleTimeout,
	)

	if err = server.Run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("error occurred: %s", err)
	}
}
