package keyboards

import (
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
)

func CheckPaymentKeyboard(loc locales.Locale, subscriptionURL string) *telego.InlineKeyboardMarkup {
	copyURLButton := tu.InlineKeyboardButton(loc.Text("copy_url_button"))
	copyURLButton.Style = "success"
	copyURLButton.CopyText = &telego.CopyTextButton{Text: subscriptionURL}
	visitURLButton := tu.InlineKeyboardButton(loc.Text("visit_url_button"))
	visitURLButton.URL = subscriptionURL

	return tu.InlineKeyboard(
		tu.InlineKeyboardRow(copyURLButton),
		tu.InlineKeyboardRow(visitURLButton),
	)
}
