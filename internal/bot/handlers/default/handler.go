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
	loc, _ := locales.Get(locales.Ru)

	_, err := ctx.Bot().SendMessage(ctx, tu.Message(
		tu.ID(update.Message.Chat.ID),
		loc.Messages.UnknownCommand,
	),
	)

	return err
}

func (h *DefaultHandler) Start(ctx *th.Context, update telego.Update) error {
	loc, _ := locales.Get(locales.Ru)

	if err := h.apiClient.CreateUser(*update.Message.From); err != nil {
		return err
	}

	msg := tu.Message(tu.ID(update.Message.Chat.ID), loc.Messages.Welcome)

	msg.ReplyMarkup = keyboards.DefaultKeyboard()
	_, err := ctx.Bot().SendMessage(ctx, msg)

	return err
}
