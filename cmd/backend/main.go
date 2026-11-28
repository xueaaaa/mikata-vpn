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
	payment_method3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/payment_method"
	payment_provider3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/payment_provider"
	user3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/user"
	"github.com/xueaaaa/mikata-vpn/internal/config"
	"github.com/xueaaaa/mikata-vpn/internal/repository"
	"github.com/xueaaaa/mikata-vpn/internal/repository/payment_method"
	"github.com/xueaaaa/mikata-vpn/internal/repository/payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/repository/user"
	payment_method2 "github.com/xueaaaa/mikata-vpn/internal/service/payment_method"
	payment_provider2 "github.com/xueaaaa/mikata-vpn/internal/service/payment_provider"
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

	userService := user2.NewService(userRepo)
	ppService := payment_provider2.NewService(ppRepo)
	pmService := payment_method2.NewService(pmRepo)

	userHandler := user3.NewHandler(userService, vldtor, logger)
	ppHandler := payment_provider3.NewHandler(ppService, vldtor, logger)
	pmHandler := payment_method3.NewHandler(pmService, vldtor, logger)

	server := backend.NewServer(
		cfg.Server.Addr,
		userHandler,
		ppHandler,
		pmHandler,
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
