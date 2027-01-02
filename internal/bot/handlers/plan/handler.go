package plan

import (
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
	order2 "github.com/xueaaaa/mikata-vpn/internal/service/order"
)

type PlanHandler struct {
	apiClient *api_client.APIClient
}

func NewHandler(apiClient *api_client.APIClient) *PlanHandler {
	return &PlanHandler{
		apiClient: apiClient,
	}
}

func (h *PlanHandler) AcceptNewOrder(ctx *th.Context, update telego.Update) error {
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

	if cfg.TelegramBot.AcceptNewOrders {
		return ctx.Next(update)
	}

	if query := update.CallbackQuery; query != nil {
		if err = ctx.Bot().AnswerCallbackQuery(ctx, &telego.AnswerCallbackQueryParams{
			CallbackQueryID: query.ID,
		}); err != nil {
			return err
		}
	}

	msg := tu.Message(tu.ID(chatID), loc.Text("order_disabled"))
	_, err = ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *PlanHandler) Buy(ctx *th.Context, update telego.Update) error {
	loc := locales.Get(update.Message.From.LanguageCode)

	msg := tu.Message(tu.ID(update.Message.Chat.ID), loc.Text("buy"))
	msg.ReplyMarkup = keyboards.PlansKeyboard(h.apiClient, update.Message.From.ID)
	_, err := ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *PlanHandler) View(ctx *th.Context, update telego.Update) error {
	query := update.CallbackQuery
	loc := locales.Get(query.From.LanguageCode)
	if err := ctx.Bot().AnswerCallbackQuery(ctx, &telego.AnswerCallbackQueryParams{
		CallbackQueryID: query.ID,
	}); err != nil {
		return err
	}

	planID, err := uuid.Parse(strings.TrimPrefix(query.Data, string(util.ViewPlan)))
	if err != nil {
		return err
	}

	plan, err := h.apiClient.GetPlan(query.From.ID, planID)
	if err != nil {
		return err
	}

	days := int(plan.Duration / (24 * time.Hour))
	var desc string
	if plan.Description != nil {
		desc = *plan.Description
	} else {
		desc = ""
	}
	description := loc.Template("plan_description", map[string]any{
		"Name":           plan.Name,
		"Description":    desc,
		"TrafficLimitGB": plan.TrafficLimitGB,
		"Duration":       loc.Plural("days", days),
		"Devices":        plan.DevicesSupported,
	})
	msg := tu.Message(tu.ID(query.Message.GetChat().ID), description)
	msg.ParseMode = "HTML"
	msg.ReplyMarkup = keyboards.PlanKeyboard(h.apiClient, query.From.ID, planID)
	_, err = ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *PlanHandler) ViewTrial(ctx *th.Context, update telego.Update) error {
	loc := locales.Get(update.Message.From.LanguageCode)
	trialPlan, err := h.apiClient.GetTrialPlan(update.Message.From.ID)
	if err != nil {
		return err
	}

	days := int(trialPlan.Duration / (24 * time.Hour))
	var desc string
	if trialPlan.Description != nil {
		desc = *trialPlan.Description
	} else {
		desc = ""
	}
	description := loc.Template("plan_description", map[string]any{
		"Name":           trialPlan.Name,
		"Description":    desc,
		"TrafficLimitGB": trialPlan.TrafficLimitGB,
		"Duration":       loc.Plural("days", days),
		"Devices":        trialPlan.DevicesSupported,
	})
	msg := tu.Message(tu.ID(update.Message.GetChat().ID), description)
	msg.ParseMode = "HTML"
	//msg.ReplyMarkup = keyboards.TrialKeyboard(loc, subs, plans)
	_, err = ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *PlanHandler) Order(ctx *th.Context, update telego.Update) error {
	query := update.CallbackQuery
	loc := locales.Get(query.From.LanguageCode)
	if err := ctx.Bot().AnswerCallbackQuery(ctx, &telego.AnswerCallbackQueryParams{
		CallbackQueryID: query.ID,
	}); err != nil {
		return err
	}

	pppID, err := uuid.Parse(strings.TrimPrefix(query.Data, string(util.CreateOrder)))
	if err != nil {
		return err
	}

	ppp, err := h.apiClient.GetPlanPaymentProvider(query.From.ID, pppID)
	if err != nil {
		return err
	}

	pp, err := h.apiClient.GetPaymentProvider(query.From.ID, ppp.PaymentProviderID)
	if err != nil {
		return err
	}

	plan, err := h.apiClient.GetPlan(query.From.ID, ppp.PlanID)
	if err != nil {
		return err
	}

	orderID, err := h.apiClient.CreateOrder(query.From.ID, ppp.PaymentProviderID, ppp.PlanID)
	if err != nil {
		return err
	}

	ord, err := h.apiClient.GetOrder(query.From.ID, orderID)
	if err != nil {
		return err
	}

	description := loc.Template("order_description", map[string]any{
		"PlanName":            plan.Name,
		"PaymentProviderName": pp.Name,
		"Amount":              ord.Price,
		"Currency":            ord.Currency,
	})
	msg := tu.Message(tu.ID(query.Message.GetChat().ID), description)
	msg.ParseMode = "HTML"
	msg.ReplyMarkup = keyboards.OrderKeyboard(loc, orderID)
	_, err = ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *PlanHandler) Pay(ctx *th.Context, update telego.Update) error {
	query := update.CallbackQuery
	loc := locales.Get(query.From.LanguageCode)
	if err := ctx.Bot().AnswerCallbackQuery(ctx, &telego.AnswerCallbackQueryParams{
		CallbackQueryID: query.ID,
	}); err != nil {
		return err
	}

	orderID, err := uuid.Parse(strings.TrimPrefix(query.Data, string(util.CreatePayment)))
	if err != nil {
		return err
	}

	paymentURL, err := h.apiClient.CreatePayment(query.From.ID, orderID)
	if err != nil {
		return err
	}

	description := loc.Template("payment_description", map[string]any{
		"URL": paymentURL,
	})
	msg := tu.Message(tu.ID(query.Message.GetChat().ID), description)
	msg.ParseMode = "HTML"
	msg.ReplyMarkup = keyboards.PayKeyboard(loc, paymentURL, orderID)
	_, err = ctx.Bot().SendMessage(ctx, msg)

	return err
}

func (h *PlanHandler) CheckPayment(ctx *th.Context, update telego.Update) error {
	query := update.CallbackQuery
	loc := locales.Get(query.From.LanguageCode)
	if err := ctx.Bot().AnswerCallbackQuery(ctx, &telego.AnswerCallbackQueryParams{
		CallbackQueryID: query.ID,
	}); err != nil {
		return err
	}

	orderID, err := uuid.Parse(strings.TrimPrefix(query.Data, string(util.CheckPayment)))
	if err != nil {
		return err
	}

	order, err := h.apiClient.GetOrder(query.From.ID, orderID)
	if err != nil {
		return err
	}

	chatID := query.Message.GetChat().ID
	msg := tu.Message(tu.ID(chatID), "")
	if order.Status != order2.OrderPaid {
		msg.Text = loc.Text("order_not_paid")
	} else if order.SubscriptionAppliedAt == nil {
		msg.Text = loc.Text("order_processing")
	} else {
		msg, err = OrderPaidMessage(h.apiClient, loc, chatID, query.From.ID, orderID)
		if err != nil {
			return err
		}
	}
	_, err = ctx.Bot().SendMessage(ctx, msg)

	return err
}

func OrderPaidMessage(
	apiClient *api_client.APIClient,
	loc locales.Locale,
	chatID int64,
	telegramID int64,
	orderID uuid.UUID,
) (*telego.SendMessageParams, error) {
	sub, err := apiClient.GetSubscriptionByOrder(telegramID, orderID)
	if err != nil {
		return nil, err
	}
	if sub.URL == nil || *sub.URL == "" {
		return nil, errors.New("subscription URL is missing")
	}

	description := loc.Template("order_paid", map[string]any{
		"SubscriptionURL": html.EscapeString(*sub.URL),
	})
	msg := tu.Message(tu.ID(chatID), description)
	msg.ParseMode = "HTML"
	msg.ReplyMarkup = keyboards.CheckPaymentKeyboard(loc, *sub.URL)

	return msg, nil
}
