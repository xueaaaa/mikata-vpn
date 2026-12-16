package bot

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	"github.com/xueaaaa/mikata-vpn/internal/bot/handlers"
	"github.com/xueaaaa/mikata-vpn/internal/config"
)

type Bot struct {
	cfg config.Config
	bot *telego.Bot
	bh  *th.BotHandler
}

func New(cfg config.Config) (*Bot, error) {
	b, err := telego.NewBot(cfg.TelegramBot.Token)
	if err != nil {
		return nil, err
	}

	return &Bot{
		cfg: cfg,
		bot: b,
	}, nil
}

func (b *Bot) Run(ctx context.Context) error {
	err := b.bot.SetWebhook(ctx, &telego.SetWebhookParams{
		URL:         b.cfg.TelegramBot.WebhookAddr,
		SecretToken: b.bot.SecretToken(),
	})
	if err != nil {
		return err
	}

	mux := http.NewServeMux()
	u, err := url.Parse(b.cfg.TelegramBot.WebhookAddr)
	if err != nil {
		return err
	}

	updates, err := b.bot.UpdatesViaWebhook(ctx, telego.WebhookHTTPServeMux(mux, u.Path, b.bot.SecretToken()))
	if err != nil {
		return err
	}

	var serverErr error
	go func() {
		if err = http.ListenAndServe(b.cfg.TelegramBot.Addr, mux); !errors.Is(http.ErrServerClosed, err) {
			serverErr = err
		}
	}()
	if serverErr != nil {
		return serverErr
	}

	bh, err := th.NewBotHandler(b.bot, updates)
	if err != nil {
		return err
	}

	var bhErr error
	defer func() {
		bhErr = bh.Stop()
	}()
	if bhErr != nil {
		return bhErr
	}

	bh.Handle(handlers.DefaultHandler, th.AnyCommand())

	err = bh.Start()
	if err != nil {
		return err
	}

	return nil
}
