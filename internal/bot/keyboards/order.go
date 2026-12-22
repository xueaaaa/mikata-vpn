package keyboards

import (
	"uuid"

	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/bot/util"
)

func OrderKeyboard(loc locales.Locale, orderID uuid.UUID) *telego.InlineKeyboardMarkup {
	createPaymentButton := tu.InlineKeyboardButton(loc.Text("create_payment_button"))
	createPaymentButton.Style = "success"
	createPaymentButton.CallbackData = string(util.CreatePayment) + orderID.String()

	return tu.InlineKeyboard(
		tu.InlineKeyboardRow(createPaymentButton),
	)
}
