package keyboards

import (
	"slices"
	"uuid"

	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/api_client"
	"github.com/xueaaaa/mikata-vpn/internal/bot/util"
	"github.com/xueaaaa/mikata-vpn/internal/service/plan_payment_provider"
)

func PlanKeyboard(apiClient *api_client.APIClient, telegramID int64, planID uuid.UUID) *telego.InlineKeyboardMarkup {
	ppps, err := apiClient.GetPlanPaymentProviders(telegramID, planID)
	if err != nil {
		return nil
	}

	ppps = slices.DeleteFunc(ppps, func(pps plan_payment_provider.PlanPaymentProvider) bool {
		return !pps.IsActive
	})

	buttons := make([]telego.InlineKeyboardButton, len(ppps))
	for i, ppp := range ppps {
		pp, err := apiClient.GetPaymentProvider(telegramID, ppp.PaymentProviderID)
		if err != nil {
			return nil
		}

		buttons[i].Text = pp.Name + " | " + ppp.Price.String() + " " + ppp.Currency
		buttons[i].CallbackData = string(util.CreateOrder) + ppp.ID.String()
	}

	rows := make([][]telego.InlineKeyboardButton, 0, len(buttons))
	for _, button := range buttons {
		rows = append(rows, tu.InlineKeyboardRow(button))
	}

	return tu.InlineKeyboard(rows...)
}
