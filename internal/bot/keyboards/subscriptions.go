package keyboards

import (
	"time"

	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/bot/util"
	"github.com/xueaaaa/mikata-vpn/internal/service/plan"
	"github.com/xueaaaa/mikata-vpn/internal/service/subscription"
)

func SubscriptionsKeyboard(
	loc locales.Locale,
	subscriptions []subscription.Subscription,
	plans []plan.Plan,
) *telego.InlineKeyboardMarkup {
	buttons := make([]telego.InlineKeyboardButton, len(subscriptions))
	now := time.Now()

	for i, s := range subscriptions {
		b := tu.InlineKeyboardButton(
			loc.Template("view_subscription_button", map[string]any{
				"Number":    i + 1,
				"Name":      plans[i].Name,
				"ExpiresAt": s.ExpiresAt,
				"Expired":   s.ExpiresAt != nil && s.ExpiresAt.Before(now),
			}),
		)
		b.CallbackData = string(util.ViewSubscription) + s.ID.String()
		buttons[i] = b
	}

	rows := make([][]telego.InlineKeyboardButton, 0, len(buttons))
	for _, button := range buttons {
		rows = append(rows, tu.InlineKeyboardRow(button))
	}

	return tu.InlineKeyboard(rows...)
}
