package handlers

import (
	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
)

func DefaultHandler(ctx *th.Context, update telego.Update) error {
	loc, _ := locales.Get(locales.Ru)

	_, err := ctx.Bot().SendMessage(ctx, tu.Message(
		tu.ID(update.Message.Chat.ID),
		loc.UnknownCommand,
	),
	)

	if err != nil {
		return err
	}
	return nil
}
