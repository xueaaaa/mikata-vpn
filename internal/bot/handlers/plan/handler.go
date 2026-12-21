package plan

import (
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/api_client"
	"github.com/xueaaaa/mikata-vpn/internal/bot/keyboards"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
)

type PlanHandler struct {
	apiClient *api_client.APIClient
}

func NewHandler(apiClient *api_client.APIClient) *PlanHandler {
	return &PlanHandler{
		apiClient: apiClient,
	}
}

func (h *PlanHandler) Buy(ctx *th.Context, update telego.Update) error {
	loc, _ := locales.Get(locales.Ru)

	msg := tu.Message(tu.ID(update.Message.Chat.ID), loc.Messages.Buy)
	msg.ReplyMarkup = keyboards.PlansKeyboard(h.apiClient, update.Message.From.ID)
	_, err := ctx.Bot().SendMessage(ctx, msg)

	return err
}
