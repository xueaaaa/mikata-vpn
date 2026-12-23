package keyboards

import (
	"uuid"

	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/bot/util"
)

func PayKeyboard(loc locales.Locale, paymentURL string, orderID uuid.UUID) *telego.InlineKeyboardMarkup {
	payButton := tu.InlineKeyboardButton(loc.Text("pay_button"))
	payButton.Style = "success"
	payButton.URL = paymentURL
	checkPaymentButton := tu.InlineKeyboardButton(loc.Text("check_payment_button"))
	checkPaymentButton.CallbackData = string(util.CheckPayment) + orderID.String()

	return tu.InlineKeyboard(
		tu.InlineKeyboardRow(payButton, checkPaymentButton),
	)
}
