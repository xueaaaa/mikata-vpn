package subscription

import (
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/api_client"
	"github.com/xueaaaa/mikata-vpn/internal/bot/keyboards"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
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
