package keyboards

import (
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
)

func PayKeyboard(loc locales.Locale, paymentURL string) *telego.InlineKeyboardMarkup {
	payButton := tu.InlineKeyboardButton(loc.Text("pay_button"))
	payButton.Style = "success"
	payButton.URL = paymentURL

	return tu.InlineKeyboard(
		tu.InlineKeyboardRow(payButton),
	)
}
