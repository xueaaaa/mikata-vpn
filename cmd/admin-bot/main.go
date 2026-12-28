package main

import (
	"context"
	"log"

	"github.com/xueaaaa/mikata-vpn/internal/admin-bot"
	"github.com/xueaaaa/mikata-vpn/internal/config"
)

func main() {
	ctx := context.Background()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("error occurred: %s", err)
	}

	b, err := bot.New(ctx, cfg)
	if err != nil {
		log.Fatalf("error occurred: %s", err)
	}

	if err = b.Run(ctx); err != nil {
		log.Fatalf("error occurred: %s", err)
	}
}
