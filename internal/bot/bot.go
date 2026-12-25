package bot

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	"github.com/xueaaaa/mikata-vpn/internal/bot/api_client"
	_default "github.com/xueaaaa/mikata-vpn/internal/bot/handlers/default"
	"github.com/xueaaaa/mikata-vpn/internal/bot/handlers/plan"
	"github.com/xueaaaa/mikata-vpn/internal/bot/handlers/subscription"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/bot/util"
	"github.com/xueaaaa/mikata-vpn/internal/config"
)

type Bot struct {
	apiClient *api_client.APIClient
	cfg       config.Config
	bot       *telego.Bot
	bh        *th.BotHandler
}

func New(ctx context.Context, cfg config.Config) (*Bot, error) {
	b, err := telego.NewBot(cfg.TelegramBot.Token, telego.WithHealthCheck(ctx))
	if err != nil {
		return nil, err
	}

	return &Bot{
		apiClient: api_client.NewAPIClient(5 * time.Second),
		cfg:       cfg,
		bot:       b,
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

	defHandler := _default.NewHandler(b.apiClient)
	planHandler := plan.NewHandler(b.apiClient)
	subscriptionHandler := subscription.NewHandler(b.apiClient)

	bh.Handle(defHandler.Start, th.CommandEqual("start"))
	bh.Handle(defHandler.Default, th.AnyCommand())

	bh.Handle(planHandler.Buy, func(ctx context.Context, update telego.Update) bool {
		if update.Message == nil || update.Message.From == nil {
			return false
		}
		loc := locales.Get(update.Message.From.LanguageCode)
		return th.TextEqual(loc.Text("buy_button"))(ctx, update)
	})
	bh.Handle(planHandler.View, th.CallbackDataPrefix(string(util.ViewPlan)))
	bh.Handle(planHandler.Order, th.CallbackDataPrefix(string(util.CreateOrder)))
	bh.Handle(planHandler.Pay, th.CallbackDataPrefix(string(util.CreatePayment)))
	bh.Handle(planHandler.CheckPayment, th.CallbackDataPrefix(string(util.CheckPayment)))

	bh.Handle(subscriptionHandler.ViewAll, func(ctx context.Context, update telego.Update) bool {
		if update.Message == nil || update.Message.From == nil {
			return false
		}
		loc := locales.Get(update.Message.From.LanguageCode)
		return th.TextEqual(loc.Text("my_subscriptions_button"))(ctx, update)
	})
	bh.Handle(subscriptionHandler.View, th.CallbackDataPrefix(string(util.ViewSubscription)))
	bh.Handle(subscriptionHandler.Renew, th.CallbackDataPrefix(string(util.RenewSubscription)))
	bh.Handle(subscriptionHandler.Order, th.CallbackDataPrefix(string(util.CreateRenewalOrder)))

	err = bh.Start()
	if err != nil {
		return err
	}

	return nil
}
