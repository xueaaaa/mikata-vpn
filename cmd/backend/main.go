package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/xueaaaa/mikata-vpn/internal/backend"
	user3 "github.com/xueaaaa/mikata-vpn/internal/backend/handlers/user"
	"github.com/xueaaaa/mikata-vpn/internal/config"
	"github.com/xueaaaa/mikata-vpn/internal/repository"
	"github.com/xueaaaa/mikata-vpn/internal/repository/user"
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

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	userRepo := user.NewRepository(pool)

	userService := user2.NewService(userRepo)

	userHandler := user3.NewHandler(userService, logger)

	server := backend.NewServer(
		cfg.Server.Addr,
		userHandler,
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
