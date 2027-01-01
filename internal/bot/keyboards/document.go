package keyboards

import (
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
)

func DocumentKeyboard(loc locales.Locale, documentURL string) *telego.InlineKeyboardMarkup {
	button := tu.InlineKeyboardButton(loc.Text("visit_url_button"))
	button.URL = documentURL
	return tu.InlineKeyboard(tu.InlineKeyboardRow(button))
}
