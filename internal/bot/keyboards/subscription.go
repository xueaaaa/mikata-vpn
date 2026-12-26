package keyboards

import (
	"uuid"

	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/bot/util"
)

func SubscriptionKeyboard(loc locales.Locale, subscriptionID uuid.UUID, subscriptionURL string) *telego.InlineKeyboardMarkup {
	renewButton := tu.InlineKeyboardButton(loc.Text("renew_button"))
	renewButton.Style = "success"
	renewButton.CallbackData = string(util.RenewSubscription) + subscriptionID.String()
	copyURLButton := tu.InlineKeyboardButton(loc.Text("copy_url_button"))
	copyURLButton.CopyText = &telego.CopyTextButton{Text: subscriptionURL}
	visitURLButton := tu.InlineKeyboardButton(loc.Text("visit_url_button"))
	visitURLButton.URL = subscriptionURL

	return tu.InlineKeyboard(
		tu.InlineKeyboardRow(renewButton),
		tu.InlineKeyboardRow(copyURLButton, visitURLButton),
	)
}
