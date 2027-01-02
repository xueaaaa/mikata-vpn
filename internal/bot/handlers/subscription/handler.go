package subscription

import (
	"encoding/base64"
	"errors"
	"html"
	"strings"
	"time"
	"uuid"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/api_client"
	"github.com/xueaaaa/mikata-vpn/internal/bot/keyboards"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/bot/util"
	"github.com/xueaaaa/mikata-vpn/internal/config"
	"github.com/xueaaaa/mikata-vpn/internal/service/plan"
)

type SubscriptionHandler struct {
	apiClient *api_client.APIClient
}

func NewHandler(apiClient *api_client.APIClient) *SubscriptionHandler {
	return &SubscriptionHandler{
		apiClient: apiClient,
	}
}

func (h *SubscriptionHandler) AcceptRenewal(ctx *th.Context, update telego.Update) error {
	var user *telego.User
	var chatID int64

	switch {
	case update.Message != nil && update.Message.From != nil:
		user = update.Message.From
		chatID = update.Message.Chat.ID
	case update.CallbackQuery != nil && update.CallbackQuery.Message != nil:
		user = &update.CallbackQuery.From
		chatID = update.CallbackQuery.Message.GetChat().ID
	default:
		return nil
	}

	loc := locales.Get(user.LanguageCode)

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if cfg.TelegramBot.AcceptRenewals {
		return ctx.Next(update)
	}

	if query := update.CallbackQuery; query != nil {
		if err = ctx.Bot().AnswerCallbackQuery(ctx, &telego.AnswerCallbackQueryParams{
			CallbackQueryID: query.ID,
		}); err != nil {
			return err
		}
	}

	msg := tu.Message(tu.ID(chatID), loc.Text("renew_disabled"))
	_, err = ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *SubscriptionHandler) ViewAll(ctx *th.Context, update telego.Update) error {
	loc := locales.Get(update.Message.From.LanguageCode)
	subs, err := h.apiClient.GetAllSubscriptions(update.Message.From.ID)
	if err != nil {
		return err
	}

	plans := make([]plan.Plan, len(subs))
	for i, v := range subs {
		p, err := h.apiClient.GetPlan(update.Message.From.ID, v.PlanID)
		if err != nil {
			return err
		}
		plans[i] = p
	}

	msg := tu.Message(tu.ID(update.Message.GetChat().ID), loc.Text("my_subscriptions"))
	msg.ParseMode = "HTML"
	msg.ReplyMarkup = keyboards.SubscriptionsKeyboard(loc, subs, plans)
	_, err = ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *SubscriptionHandler) View(ctx *th.Context, update telego.Update) error {
	query := update.CallbackQuery
	loc := locales.Get(query.From.LanguageCode)
	if err := ctx.Bot().AnswerCallbackQuery(ctx, &telego.AnswerCallbackQueryParams{
		CallbackQueryID: query.ID,
	}); err != nil {
		return err
	}

	subID, err := uuid.Parse(strings.TrimPrefix(query.Data, string(util.ViewSubscription)))
	if err != nil {
		return err
	}

	sub, err := h.apiClient.GetSubscription(query.From.ID, subID)
	if err != nil {
		return err
	}

	p, err := h.apiClient.GetPlan(query.From.ID, sub.PlanID)
	if err != nil {
		return err
	}

	days := int(p.Duration / (24 * time.Hour))
	desc := loc.Template("subscription_description", map[string]any{
		"Name":           p.Name,
		"URL":            sub.URL,
		"TrafficLimitGB": p.TrafficLimitGB,
		"Duration":       loc.Plural("days", days),
		"Devices":        p.DevicesSupported,
		"CreatedAt":      sub.CreatedAt,
		"ExpiresAt":      sub.ExpiresAt,
		"Expired":        sub.ExpiresAt != nil && sub.ExpiresAt.Before(time.Now()),
	})
	msg := tu.Message(tu.ID(query.Message.GetChat().ID), desc)
	msg.ParseMode = "HTML"
	if p.IsActive && sub.URL != nil {
		msg.ReplyMarkup = keyboards.SubscriptionKeyboard(loc, sub.ID, *sub.URL, p.IsTrial)
	}
	_, err = ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *SubscriptionHandler) Renew(ctx *th.Context, update telego.Update) error {
	query := update.CallbackQuery
	loc := locales.Get(query.From.LanguageCode)
	if err := ctx.Bot().AnswerCallbackQuery(ctx, &telego.AnswerCallbackQueryParams{
		CallbackQueryID: query.ID,
	}); err != nil {
		return err
	}

	subID, err := uuid.Parse(strings.TrimPrefix(query.Data, string(util.RenewSubscription)))
	if err != nil {
		return err
	}

	sub, err := h.apiClient.GetSubscription(query.From.ID, subID)
	if err != nil {
		return err
	}

	keyboard := keyboards.RenewKeyboard(h.apiClient, query.From.ID, sub.ID, sub.PlanID)
	msg := tu.Message(tu.ID(query.Message.GetChat().ID), loc.Text("renew"))
	if keyboard == nil {
		msg.Text = loc.Text("renew_unavailable")
	} else {
		msg.ReplyMarkup = keyboard
	}
	_, err = ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *SubscriptionHandler) Order(ctx *th.Context, update telego.Update) error {
	query := update.CallbackQuery
	loc := locales.Get(query.From.LanguageCode)
	if err := ctx.Bot().AnswerCallbackQuery(ctx, &telego.AnswerCallbackQueryParams{
		CallbackQueryID: query.ID,
	}); err != nil {
		return err
	}

	data, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(query.Data, string(util.CreateRenewalOrder)))
	if err != nil {
		return err
	}
	if len(data) != 32 {
		return errors.New("invalid renewal callback data")
	}

	subscriptionID := uuid.UUID(data[:16])
	paymentProviderID := uuid.UUID(data[16:])
	orderID, err := h.apiClient.CreateRenewalOrder(query.From.ID, subscriptionID, paymentProviderID)
	if err != nil {
		return err
	}

	ord, err := h.apiClient.GetOrder(query.From.ID, orderID)
	if err != nil {
		return err
	}

	pp, err := h.apiClient.GetPaymentProvider(query.From.ID, ord.PaymentProviderID)
	if err != nil {
		return err
	}

	p, err := h.apiClient.GetPlan(query.From.ID, ord.PlanID)
	if err != nil {
		return err
	}

	description := loc.Template("renew_order_description", map[string]any{
		"PlanName":            html.EscapeString(p.Name),
		"PaymentProviderName": html.EscapeString(pp.Name),
		"Duration":            loc.Plural("days", ord.DurationDays),
		"Amount":              ord.Price,
		"Currency":            html.EscapeString(ord.Currency),
	})
	msg := tu.Message(tu.ID(query.Message.GetChat().ID), description)
	msg.ParseMode = "HTML"
	msg.ReplyMarkup = keyboards.OrderKeyboard(loc, orderID)
	_, err = ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *SubscriptionHandler) Trial(ctx *th.Context, update telego.Update) error {
	query := update.CallbackQuery
	loc := locales.Get(query.From.LanguageCode)
	if err := ctx.Bot().AnswerCallbackQuery(ctx, &telego.AnswerCallbackQueryParams{
		CallbackQueryID: query.ID,
	}); err != nil {
		return err
	}

	id, err := h.apiClient.CreateTrial(query.From.ID)
	if err != nil {
		return err
	}

	sub, err := h.apiClient.GetSubscription(query.From.ID, id)
	if err != nil {
		return err
	}

	chatID := query.Message.GetChat().ID

	msg := tu.Message(tu.ID(chatID), loc.Text("trial_success"))
	msg.ReplyMarkup = keyboards.DefaultKeyboard(loc, true)

	_, err = ctx.Bot().SendMessage(ctx, msg)
	if err != nil {
		return err
	}

	description := loc.Template("trial_activated", map[string]any{
		"SubscriptionURL": html.EscapeString(*sub.URL),
	})
	msg = tu.Message(tu.ID(chatID), description)
	msg.ParseMode = "HTML"
	msg.ReplyMarkup = keyboards.CheckPaymentKeyboard(loc, *sub.URL)

	_, err = ctx.Bot().SendMessage(ctx, msg)
	return err
}
