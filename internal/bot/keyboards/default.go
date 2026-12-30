package keyboards

import (
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
)

func DefaultKeyboard(loc locales.Locale) *telego.ReplyKeyboardMarkup {
	buyButton := tu.KeyboardButton(loc.Text("buy_button"))
	buyButton.Style = "success"
	mySubsButton := tu.KeyboardButton(loc.Text("my_subscriptions_button"))
	mySubsButton.Style = "primary"
	supportButton := tu.KeyboardButton(loc.Text("contacts_button"))
	privacyPolicyButton := tu.KeyboardButton(loc.Text("privacy_policy_button"))
	userAgreementButton := tu.KeyboardButton(loc.Text("user_agreement_button"))
	refundPolicyButton := tu.KeyboardButton(loc.Text("refund_policy_button"))

	return tu.Keyboard(
		tu.KeyboardRow(buyButton),
		tu.KeyboardRow(mySubsButton),
		tu.KeyboardRow(supportButton),
		tu.KeyboardRow(privacyPolicyButton, userAgreementButton, refundPolicyButton),
	).WithResizeKeyboard()
}
