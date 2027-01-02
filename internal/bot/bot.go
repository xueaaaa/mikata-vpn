package bot

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"time"
	"uuid"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/api_client"
	_default "github.com/xueaaaa/mikata-vpn/internal/bot/handlers/default"
	"github.com/xueaaaa/mikata-vpn/internal/bot/handlers/plan"
	"github.com/xueaaaa/mikata-vpn/internal/bot/handlers/subscription"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/bot/util"
	"github.com/xueaaaa/mikata-vpn/internal/config"
	"github.com/xueaaaa/mikata-vpn/internal/service/notification"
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

	bh.Use(defHandler.AcceptMessage)

	bh.Handle(defHandler.Start, th.CommandEqual("start"))
	bh.Handle(defHandler.ProceedSubscription, th.CallbackDataPrefix(string(util.CheckSubscription)))
	bh.Handle(defHandler.Contacts, func(ctx context.Context, update telego.Update) bool {
		if update.Message == nil || update.Message.From == nil {
			return false
		}
		loc := locales.Get(update.Message.From.LanguageCode)
		return th.TextEqual(loc.Text("contacts_button"))(ctx, update)
	})
	bh.Handle(defHandler.PrivacyPolicy, func(ctx context.Context, update telego.Update) bool {
		if update.Message == nil || update.Message.From == nil {
			return false
		}
		loc := locales.Get(update.Message.From.LanguageCode)
		return th.TextEqual(loc.Text("privacy_policy_button"))(ctx, update)
	})
	bh.Handle(defHandler.UserAgreement, func(ctx context.Context, update telego.Update) bool {
		if update.Message == nil || update.Message.From == nil {
			return false
		}
		loc := locales.Get(update.Message.From.LanguageCode)
		return th.TextEqual(loc.Text("user_agreement_button"))(ctx, update)
	})
	bh.Handle(defHandler.RefundPolicy, func(ctx context.Context, update telego.Update) bool {
		if update.Message == nil || update.Message.From == nil {
			return false
		}
		loc := locales.Get(update.Message.From.LanguageCode)
		return th.TextEqual(loc.Text("refund_policy_button"))(ctx, update)
	})
	bh.Handle(defHandler.Default, th.AnyCommand())

	bh.Use(defHandler.RequireSubscription)

	bh.Handle(planHandler.ViewTrial, func(ctx context.Context, update telego.Update) bool {
		if update.Message == nil || update.Message.From == nil {
			return false
		}
		loc := locales.Get(update.Message.From.LanguageCode)
		return th.TextEqual(loc.Text("trial_button"))(ctx, update)
	})
	bh.Handle(planHandler.Buy, func(ctx context.Context, update telego.Update) bool {
		if update.Message == nil || update.Message.From == nil {
			return false
		}
		loc := locales.Get(update.Message.From.LanguageCode)
		return th.TextEqual(loc.Text("buy_button"))(ctx, update)
	})
	bh.Handle(planHandler.View, th.CallbackDataPrefix(string(util.ViewPlan)))
	orders := bh.Group(th.CallbackDataPrefix(string(util.CreateOrder)))
	orders.Use(planHandler.AcceptNewOrder)
	orders.Handle(planHandler.Order)
	bh.Handle(planHandler.Pay, th.CallbackDataPrefix(string(util.CreatePayment)))
	bh.Handle(planHandler.CheckPayment, th.CallbackDataPrefix(string(util.CheckPayment)))

	trials := bh.Group(th.CallbackDataPrefix(string(util.ActivateTrial)))
	trials.Use(planHandler.AcceptNewOrder)
	trials.Handle(subscriptionHandler.Trial)
	bh.Handle(subscriptionHandler.ViewAll, func(ctx context.Context, update telego.Update) bool {
		if update.Message == nil || update.Message.From == nil {
			return false
		}
		loc := locales.Get(update.Message.From.LanguageCode)
		return th.TextEqual(loc.Text("my_subscriptions_button"))(ctx, update)
	})
	bh.Handle(subscriptionHandler.View, th.CallbackDataPrefix(string(util.ViewSubscription)))
	renew := th.CallbackDataPrefix(string(util.RenewSubscription))
	order := th.CallbackDataPrefix(string(util.CreateRenewalOrder))
	renewals := bh.Group(th.Or(renew, order))
	renewals.Use(subscriptionHandler.AcceptRenewal)
	renewals.Handle(subscriptionHandler.Renew, renew)
	renewals.Handle(subscriptionHandler.Order, order)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go b.SendNotifications(ctx)

	err = bh.Start()
	if err != nil {
		return err
	}

	return nil
}

func (b *Bot) SendNotifications(ctx context.Context) {
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()

	telegramID := b.cfg.DefaultAdmin.TelegramID
	loc := locales.Get("ru")
	pending := make(map[notification.NotificationRecipient]bool)

loop:
	for {
		select {
		case <-t.C:
			notifications, err := b.apiClient.GetUnsent(telegramID)
			if err != nil {
				log.Printf("get unsent notifications: %s", err)
				continue
			}

			for _, n := range notifications {
				for _, r := range n.Recipients {
					if ctx.Err() != nil {
						break loop
					}
					if r.SentAt != nil {
						continue
					}

					if !pending[r] {
						msg, err := b.notificationMessage(loc, n, r.TelegramID)
						if err != nil {
							log.Printf("prepare notification %s for %s: %s", n.ID, r.UserID, err)
							continue
						}
						if msg == nil {
							continue
						}

						_, err = b.bot.SendMessage(ctx, msg)
						if err != nil {
							log.Printf("send notification %s to %s: %s", n.ID, r.UserID, err)
							continue
						}
					}

					err = b.apiClient.MarkSent(telegramID, n.ID, r.UserID)
					if err != nil {
						pending[r] = true
						log.Printf("mark notification %s as sent to %s: %s", n.ID, r.UserID, err)
						continue
					}

					delete(pending, r)
				}
			}
		case <-ctx.Done():
			break loop
		}
	}
}

func (b *Bot) notificationMessage(loc locales.Locale, n notification.Notification, telegramID int64) (*telego.SendMessageParams, error) {
	if n.Type == notification.SubscriptionProcessed && n.Message != "" {
		orderID, err := uuid.Parse(n.Message)
		if err != nil {
			return nil, err
		}

		return plan.OrderPaidMessage(b.apiClient, loc, telegramID, telegramID, orderID)
	}

	text := notificationText(loc, n)
	if text == "" {
		return nil, nil
	}

	return tu.Message(tu.ID(telegramID), text), nil
}

func notificationText(loc locales.Locale, n notification.Notification) string {
	switch n.Type {
	case notification.General:
		return n.Message
	case notification.SubscriptionProcessed:
		return loc.Text("subscription_processed")
	case notification.ApproachingPayment:
		d, err := time.ParseDuration(n.Message)
		if err != nil {
			return loc.Text("subscription_expiring")
		}

		var duration string
		switch {
		case d%(24*time.Hour) == 0:
			duration = loc.Plural("days", int(d/(24*time.Hour)))
		case d%time.Hour == 0:
			duration = loc.Plural("hours", int(d/time.Hour))
		default:
			duration = loc.Plural("minutes", int(d/time.Minute))
		}

		return loc.Template("approaching_payment", map[string]any{
			"Duration": duration,
		})
	case notification.SubscriptionExpired:
		return loc.Text("subscription_expired")
	default:
		return ""
	}
}
