package keyboards

import (
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/util"
)

func Button(text string, prefix util.CallbackDataPrefix, action, id string) telego.InlineKeyboardButton {
	return telego.InlineKeyboardButton{Text: text, CallbackData: string(prefix) + action + ":" + id}
}

func ActionsKeyboard(loc locales.Locale, prefix util.CallbackDataPrefix, id string, active bool) *telego.InlineKeyboardMarkup {
	action := "enable"
	if active {
		action = "disable"
	}
	if prefix == util.User {
		action = "block"
		if active {
			action = "unblock"
		}
	}
	return tu.InlineKeyboard(
		tu.InlineKeyboardRow(Button(loc.Text(action), prefix, action, id), Button(loc.Text("delete"), prefix, "delete", id)),
	)
}

func ConfirmKeyboard(loc locales.Locale, prefix util.CallbackDataPrefix, id string) *telego.InlineKeyboardMarkup {
	return tu.InlineKeyboard(tu.InlineKeyboardRow(
		Button(loc.Text("confirm"), prefix, "confirm", id),
		Button(loc.Text("cancel"), prefix, "cancel", id),
	))
}

func ViewKeyboard(loc locales.Locale, prefix util.CallbackDataPrefix, id string) *telego.InlineKeyboardMarkup {
	return tu.InlineKeyboard(tu.InlineKeyboardRow(Button(loc.Text("view"), prefix, "view", id)))
}
