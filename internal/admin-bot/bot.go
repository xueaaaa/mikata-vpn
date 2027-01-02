package bot

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/api_client"
	_default "github.com/xueaaaa/mikata-vpn/internal/admin-bot/handlers/default"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/handlers/notification"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/handlers/payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/handlers/plan"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/handlers/plan_payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/handlers/user"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/util"
	"github.com/xueaaaa/mikata-vpn/internal/config"
)

type Bot struct {
	apiClient *api_client.APIClient
	cfg       config.Config
	bot       *telego.Bot
}

func New(ctx context.Context, cfg config.Config) (*Bot, error) {
	admin := cfg.TelegramAdminBot
	if cfg.DefaultAdmin.TelegramID <= 0 || admin.Token == "" || admin.Addr == "" || admin.WebhookAddr == "" {
		return nil, errors.New("missing admin bot configuration")
	}
	if admin.Token == cfg.TelegramBot.Token || admin.WebhookAddr == cfg.TelegramBot.WebhookAddr {
		return nil, errors.New("admin bot requires a separate token and webhook")
	}
	b, err := telego.NewBot(admin.Token, telego.WithHealthCheck(ctx))
	if err != nil {
		return nil, err
	}
	return &Bot{apiClient: api_client.NewAPIClient(5 * time.Second), cfg: cfg, bot: b}, nil
}

func (b *Bot) Run(ctx context.Context) error {
	admin := b.cfg.TelegramAdminBot
	u, err := url.Parse(admin.WebhookAddr)
	if err != nil {
		return err
	}
	if u.Scheme != "https" || u.Host == "" {
		return errors.New("invalid admin webhook URL")
	}
	path := u.Path
	if path == "" {
		path = "/"
	}
	mux := http.NewServeMux()
	secret := b.bot.SecretToken()
	updates, err := b.bot.UpdatesViaWebhook(ctx, telego.WebhookHTTPServeMux(mux, path, secret))
	if err != nil {
		return err
	}
	bh, err := th.NewBotHandler(b.bot, updates)
	if err != nil {
		return err
	}
	defer bh.Stop()

	defHandler := _default.NewHandler(b.apiClient)
	planHandler := plan.NewHandler(b.apiClient)
	providerHandler := payment_provider.NewHandler(b.apiClient)
	priceHandler := plan_payment_provider.NewHandler(b.apiClient)
	userHandler := user.NewHandler(b.apiClient)
	notificationHandler := notification.NewHandler(b.apiClient)

	bh.Use(b.authorize)
	bh.Handle(defHandler.Start, th.CommandEqual("start"))
	bh.Handle(defHandler.Start, th.CommandEqual("help"))
	bh.Handle(planHandler.ViewAll, button("plans_button"))
	bh.Handle(planHandler.Trials, button("trials_button"))
	bh.Handle(defHandler.Help("users"), button("users_button"))
	bh.Handle(defHandler.Help("providers"), button("providers_button"))
	bh.Handle(defHandler.Help("prices"), button("prices_button"))
	bh.Handle(defHandler.Help("notifications"), button("notifications_button"))

	bh.Handle(planHandler.ViewAll, th.CommandEqual("plans"))
	bh.Handle(planHandler.View, th.CommandEqual("plan"))
	bh.Handle(planHandler.Create, th.CommandEqual("new_plan"))
	bh.Handle(planHandler.Trials, th.CommandEqual("trials"))
	bh.Handle(planHandler.CreateTrial, th.CommandEqual("new_trial"))
	bh.Handle(planHandler.Edit, th.CommandEqual("edit_plan"))
	bh.Handle(planHandler.View, th.CallbackDataPrefix(string(util.Plan)))

	bh.Handle(providerHandler.View, th.CommandEqual("provider"))
	bh.Handle(providerHandler.Create, th.CommandEqual("new_provider"))
	bh.Handle(providerHandler.Edit, th.CommandEqual("edit_provider"))
	bh.Handle(providerHandler.View, th.CallbackDataPrefix(string(util.Provider)))

	bh.Handle(priceHandler.View, th.CommandEqual("price"))
	bh.Handle(priceHandler.Create, th.CommandEqual("new_price"))
	bh.Handle(priceHandler.Edit, th.CommandEqual("edit_price"))
	bh.Handle(priceHandler.View, th.CallbackDataPrefix(string(util.Price)))

	bh.Handle(userHandler.View, th.CommandEqual("user"))
	bh.Handle(userHandler.Edit, th.CommandEqual("username"))
	bh.Handle(userHandler.View, th.CallbackDataPrefix(string(util.User)))

	bh.Handle(notificationHandler.Create, th.CommandEqual("notify"))
	bh.Handle(notificationHandler.ViewAll, th.CommandEqual("unsent"))
	bh.Handle(notificationHandler.View, th.CommandEqual("notification"))
	bh.Handle(notificationHandler.View, th.CallbackDataPrefix(string(util.Notification)))
	bh.Handle(defHandler.Default, th.AnyCommand())

	listener, err := net.Listen("tcp", admin.Addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	err = b.bot.SetWebhook(ctx, &telego.SetWebhookParams{URL: admin.WebhookAddr, SecretToken: secret})
	if err != nil {
		return err
	}

	server := &http.Server{Handler: mux, ReadHeaderTimeout: b.cfg.Server.ReadHeaderTimeout}
	defer server.Close()
	done := make(chan error, 2)
	go func() { done <- server.Serve(listener) }()
	go func() { done <- bh.Start() }()
	select {
	case err = <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func button(key string) th.Predicate {
	return func(ctx context.Context, update telego.Update) bool {
		if update.Message == nil || update.Message.From == nil {
			return false
		}
		loc := locales.Get(update.Message.From.LanguageCode)
		return th.TextEqual(loc.Text(key))(ctx, update)
	}
}

func (b *Bot) allowed(update telego.Update) bool {
	id := b.cfg.DefaultAdmin.TelegramID
	if id <= 0 {
		return false
	}
	if q := update.CallbackQuery; q != nil {
		return update.Message == nil && q.From.ID == id && q.Message != nil && q.Message.GetChat().ID == id && q.Message.GetChat().Type == "private"
	}
	m := update.Message
	return m != nil && m.From != nil && m.From.ID == id && m.Chat.ID == id && m.Chat.Type == "private"
}

func (b *Bot) authorize(ctx *th.Context, update telego.Update) error {
	if !b.allowed(update) {
		return nil
	}
	_, loc := util.Details(update)
	if q := update.CallbackQuery; q != nil {
		if err := ctx.Bot().AnswerCallbackQuery(ctx, &telego.AnswerCallbackQueryParams{CallbackQueryID: q.ID}); err != nil {
			return err
		}
		if strings.Contains(q.Data, ":confirm:") || strings.Contains(q.Data, ":cancel:") {
			_, err := ctx.Bot().EditMessageReplyMarkup(ctx, &telego.EditMessageReplyMarkupParams{
				ChatID:    tu.ID(q.Message.GetChat().ID),
				MessageID: q.Message.GetMessageID(),
			})
			if err != nil {
				return err
			}
		}
		if strings.Contains(q.Data, ":cancel:") {
			return util.Reply(ctx, update, loc.Text("cancelled"), nil)
		}
	}
	err := ctx.Next(update)
	if err == nil {
		return nil
	}
	key := "error"
	var response api_client.ResponseError
	if errors.Is(err, util.ErrInvalidInput) {
		key = "invalid"
	} else if errors.As(err, &response) {
		switch response.StatusCode {
		case 400, 422:
			key = "invalid"
		case 401, 403:
			key = "forbidden"
		case 404:
			key = "not_found"
		case 409:
			key = "conflict"
		}
	}
	log.Printf("admin bot: %s", err)
	return util.Reply(ctx, update, loc.Text(key), nil)
}
