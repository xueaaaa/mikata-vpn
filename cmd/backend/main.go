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
	order3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/order"
	payment_provider3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/payment_provider"
	plan3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan"
	plan_payment_provider3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan_payment_provider"
	user3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/user"
	"github.com/xueaaaa/mikata-vpn/internal/config"
	"github.com/xueaaaa/mikata-vpn/internal/payment_gateway"
	"github.com/xueaaaa/mikata-vpn/internal/payment_gateway/mock"
	"github.com/xueaaaa/mikata-vpn/internal/repository"
	"github.com/xueaaaa/mikata-vpn/internal/repository/order"
	"github.com/xueaaaa/mikata-vpn/internal/repository/payment"
	"github.com/xueaaaa/mikata-vpn/internal/repository/payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/repository/plan"
	"github.com/xueaaaa/mikata-vpn/internal/repository/plan_payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/repository/user"
	order2 "github.com/xueaaaa/mikata-vpn/internal/service/order"
	payment2 "github.com/xueaaaa/mikata-vpn/internal/service/payment"
	payment_provider2 "github.com/xueaaaa/mikata-vpn/internal/service/payment_provider"
	plan2 "github.com/xueaaaa/mikata-vpn/internal/service/plan"
	plan_payment_provider2 "github.com/xueaaaa/mikata-vpn/internal/service/plan_payment_provider"
	user2 "github.com/xueaaaa/mikata-vpn/internal/service/user"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("error occurred: %s", err)
		return
	}

	pool, err := repository.NewPostgres(ctx, cfg)
	if err != nil {
		log.Fatalf("error occurred: %s", err)
		return
	}

	vldtor := validator.New(validator.WithRequiredStructEnabled())

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	userRepo := user.NewRepository(pool)
	ppRepo := payment_provider.NewRepository(pool)
	planRepo := plan.NewRepository(pool)
	pppRepo := plan_payment_provider.NewRepository(pool)
	orderRepo := order.NewRepository(pool)
	paymentRepo := payment.NewRepository(pool)

	userService := user2.NewService(userRepo)
	ppService := payment_provider2.NewService(ppRepo)
	registry := payment_gateway.NewRegistry(ppService)
	planService := plan2.NewService(planRepo)
	pppService := plan_payment_provider2.NewService(pppRepo)
	orderService := order2.NewService(orderRepo)
	paymentService := payment2.NewService(paymentRepo, registry)

	userHandler := user3.NewHandler(userService, vldtor, logger)
	ppHandler := payment_provider3.NewHandler(ppService, vldtor, logger)
	planHandler := plan3.NewHandler(planService, vldtor, logger)
	pppHandler := plan_payment_provider3.NewHandler(pppService, vldtor, logger)
	orderHandler := order3.NewHandler(orderService, paymentService, registry, vldtor, logger)

	mockGateway := &mock.MockGateway{}
	mockGateway.Init(logger, "https://mockgateway.com/api/base/rukassa-hr4odh", 5*time.Second)

	_, err = registry.Register(
		"mock",
		"mock",
		true,
		mockGateway,
	)
	if err != nil {
		log.Fatalf("error occurred: %s", err)
		return
	}

	_, err = userService.CreateAdmin(ctx, cfg.DefaultAdmin.TelegramID, cfg.DefaultAdmin.Username)
	if err != nil {
		log.Fatalf("error occurred: %s", err)
		return
	}

	server := backend.NewServer(
		cfg.Server.Addr,
		userHandler,
		userService,
		ppHandler,
		planHandler,
		pppHandler,
		orderHandler,
		cfg.Server.ReadHeaderTimeout,
		cfg.Server.ReadTimeout,
		cfg.Server.WriteTimeout,
		cfg.Server.IdleTimeout,
	)

	if err = server.Run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("error occurred: %s", err)
		return
	}
}
