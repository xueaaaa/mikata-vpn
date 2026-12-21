package keyboards

import (
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
)

func DefaultKeyboard() *telego.ReplyKeyboardMarkup {
	loc, _ := locales.Get(locales.Ru)

	buyButton := tu.KeyboardButton(loc.Buttons.Buy)

	buyButton.Style = "success"

	return tu.Keyboard(
		tu.KeyboardRow(
			buyButton,
		),
	).WithResizeKeyboard()
}
