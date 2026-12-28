package keyboards

import (
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/bot/util"
)

func StartKeyboard(loc locales.Locale, channelLink string) *telego.InlineKeyboardMarkup {
	viewChannelButton := tu.InlineKeyboardButton(loc.Text("subscribe_button"))
	viewChannelButton.URL = channelLink
	checkSubscriptionButton := tu.InlineKeyboardButton(loc.Text("check_subscription_button"))
	checkSubscriptionButton.Style = "success"
	checkSubscriptionButton.CallbackData = string(util.CheckSubscription)

	return tu.InlineKeyboard(
		tu.InlineKeyboardRow(viewChannelButton, checkSubscriptionButton),
	)
}
