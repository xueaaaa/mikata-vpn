package keyboards

import (
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/locales"
)

func DefaultKeyboard(loc locales.Locale) *telego.ReplyKeyboardMarkup {
	return tu.Keyboard(
		tu.KeyboardRow(tu.KeyboardButton(loc.Text("plans_button")), tu.KeyboardButton(loc.Text("users_button"))),
		tu.KeyboardRow(tu.KeyboardButton(loc.Text("providers_button")), tu.KeyboardButton(loc.Text("prices_button"))),
		tu.KeyboardRow(tu.KeyboardButton(loc.Text("trials_button")), tu.KeyboardButton(loc.Text("notifications_button"))),
	).WithResizeKeyboard()
}
