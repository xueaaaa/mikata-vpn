package _default

import (
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/api_client"
	"github.com/xueaaaa/mikata-vpn/internal/bot/keyboards"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
)

type DefaultHandler struct {
	apiClient *api_client.APIClient
}

func NewHandler(apiClient *api_client.APIClient) *DefaultHandler {
	return &DefaultHandler{
		apiClient: apiClient,
	}
}

func (h *DefaultHandler) Default(ctx *th.Context, update telego.Update) error {
	loc := locales.Get(update.Message.From.LanguageCode)

	_, err := ctx.Bot().SendMessage(ctx, tu.Message(
		tu.ID(update.Message.Chat.ID),
		loc.Text("unknown_command"),
	),
	)

	return err
}

func (h *DefaultHandler) Start(ctx *th.Context, update telego.Update) error {
	loc := locales.Get(update.Message.From.LanguageCode)

	if err := h.apiClient.CreateUser(*update.Message.From); err != nil {
		return err
	}

	msg := tu.Message(tu.ID(update.Message.Chat.ID), loc.Text("welcome"))

	msg.ReplyMarkup = keyboards.DefaultKeyboard(loc)
	_, err := ctx.Bot().SendMessage(ctx, msg)

	return err
}
