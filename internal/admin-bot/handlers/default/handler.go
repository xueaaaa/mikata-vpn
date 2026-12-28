package _default

import (
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/api_client"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/keyboards"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/util"
)

type DefaultHandler struct{ apiClient *api_client.APIClient }

func NewHandler(apiClient *api_client.APIClient) *DefaultHandler {
	return &DefaultHandler{apiClient: apiClient}
}

func (h *DefaultHandler) Start(ctx *th.Context, update telego.Update) error {
	loc := locales.Get(update.Message.From.LanguageCode)
	msg := tu.Message(tu.ID(update.Message.Chat.ID), loc.Text("welcome"))
	msg.ReplyMarkup = keyboards.DefaultKeyboard(loc)
	_, err := ctx.Bot().SendMessage(ctx, msg)
	return err
}

func (h *DefaultHandler) Default(ctx *th.Context, update telego.Update) error {
	loc := locales.Get(update.Message.From.LanguageCode)
	return util.Reply(ctx, update, loc.Text("unknown_command"), nil)
}

func (h *DefaultHandler) Help(section string) th.Handler {
	return func(ctx *th.Context, update telego.Update) error {
		loc := locales.Get(update.Message.From.LanguageCode)
		return util.Reply(ctx, update, loc.Text(section), nil)
	}
}
