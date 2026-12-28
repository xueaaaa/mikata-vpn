package util

import (
	"errors"
	"strconv"
	"strings"
	"uuid"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/locales"
)

var ErrInvalidInput = errors.New("invalid input")

func Arguments(update telego.Update) string {
	_, args, _ := strings.Cut(strings.TrimSpace(update.Message.Text), " ")
	return strings.TrimSpace(args)
}

func Action(update telego.Update, prefix CallbackDataPrefix) (string, string) {
	if update.CallbackQuery == nil {
		return "view", Arguments(update)
	}
	action, id, _ := strings.Cut(strings.TrimPrefix(update.CallbackQuery.Data, string(prefix)), ":")
	return action, id
}

func Details(update telego.Update) (int64, locales.Locale) {
	if q := update.CallbackQuery; q != nil {
		return q.From.ID, locales.Get(q.From.LanguageCode)
	}
	return update.Message.From.ID, locales.Get(update.Message.From.LanguageCode)
}

func Number(value string) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		return 0, ErrInvalidInput
	}
	return n, nil
}

func ID(value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil() {
		return uuid.Nil(), ErrInvalidInput
	}
	return id, nil
}

func Reply(ctx *th.Context, update telego.Update, text string, keyboard *telego.InlineKeyboardMarkup) error {
	id, _ := Details(update)
	msg := tu.Message(tu.ID(id), text)
	if keyboard != nil {
		msg.ReplyMarkup = keyboard
	}
	_, err := ctx.Bot().SendMessage(ctx, msg)
	return err
}
