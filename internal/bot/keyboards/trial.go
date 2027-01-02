package keyboards

import (
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/bot/util"
)

func TrialKeyboard(loc locales.Locale) *telego.InlineKeyboardMarkup {
	activateButton := tu.InlineKeyboardButton(loc.Text("activate_trial_button"))
	activateButton.Style = "success"
	activateButton.CallbackData = string(util.ActivateTrial)

	return tu.InlineKeyboard(
		tu.InlineKeyboardRow(activateButton),
	)
}
