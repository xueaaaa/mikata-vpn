package keyboards

import (
	"uuid"

	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/bot/util"
)

func SubscriptionKeyboard(loc locales.Locale, subscriptionID uuid.UUID) *telego.InlineKeyboardMarkup {
	renewButton := tu.InlineKeyboardButton(loc.Text("renew_button"))
	renewButton.Style = "success"
	renewButton.CallbackData = string(util.RenewSubscription) + subscriptionID.String()

	return tu.InlineKeyboard(
		tu.InlineKeyboardRow(renewButton),
	)
}
