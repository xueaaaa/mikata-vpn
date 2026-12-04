package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/xueaaaa/mikata-vpn/internal/backend"
	order3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/order"
	payment_method3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/payment_method"
	payment_provider3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/payment_provider"
	plan3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan"
	plan_payment_method3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan_payment_method"
	user3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/user"
	"github.com/xueaaaa/mikata-vpn/internal/config"
	"github.com/xueaaaa/mikata-vpn/internal/repository"
	"github.com/xueaaaa/mikata-vpn/internal/repository/order"
	"github.com/xueaaaa/mikata-vpn/internal/repository/payment"
	"github.com/xueaaaa/mikata-vpn/internal/repository/payment_method"
	"github.com/xueaaaa/mikata-vpn/internal/repository/payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/repository/plan"
	"github.com/xueaaaa/mikata-vpn/internal/repository/plan_payment_method"
	"github.com/xueaaaa/mikata-vpn/internal/repository/user"
	order2 "github.com/xueaaaa/mikata-vpn/internal/service/order"
	payment2 "github.com/xueaaaa/mikata-vpn/internal/service/payment"
	payment_method2 "github.com/xueaaaa/mikata-vpn/internal/service/payment_method"
	payment_provider2 "github.com/xueaaaa/mikata-vpn/internal/service/payment_provider"
	plan2 "github.com/xueaaaa/mikata-vpn/internal/service/plan"
	plan_payment_method2 "github.com/xueaaaa/mikata-vpn/internal/service/plan_payment_method"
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
	pmRepo := payment_method.NewRepository(pool)
	planRepo := plan.NewRepository(pool)
	ppmRepo := plan_payment_method.NewRepository(pool)
	orderRepo := order.NewRepository(pool)
	paymentRepo := payment.NewRepository(pool)

	userService := user2.NewService(userRepo)
	ppService := payment_provider2.NewService(ppRepo)
	pmService := payment_method2.NewService(pmRepo)
	planService := plan2.NewService(planRepo)
	ppmService := plan_payment_method2.NewService(ppmRepo)
	orderService := order2.NewService(orderRepo)
	paymentService := payment2.NewService(paymentRepo)

	userHandler := user3.NewHandler(userService, vldtor, logger)
	ppHandler := payment_provider3.NewHandler(ppService, vldtor, logger)
	pmHandler := payment_method3.NewHandler(pmService, vldtor, logger)
	planHandler := plan3.NewHandler(planService, vldtor, logger)
	ppmHandler := plan_payment_method3.NewHandler(ppmService, vldtor, logger)
	orderHandler := order3.NewHandler(orderService, paymentService, vldtor, logger)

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
		pmHandler,
		planHandler,
		ppmHandler,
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
