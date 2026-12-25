package keyboards

import (
	"encoding/base64"
	"uuid"

	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/api_client"
	"github.com/xueaaaa/mikata-vpn/internal/bot/util"
)

func RenewKeyboard(
	apiClient *api_client.APIClient,
	telegramID int64,
	subscriptionID uuid.UUID,
	planID uuid.UUID,
) *telego.InlineKeyboardMarkup {
	ppps, err := apiClient.GetPlanPaymentProviders(telegramID, planID)
	if err != nil {
		return nil
	}

	rows := make([][]telego.InlineKeyboardButton, 0, len(ppps))
	for _, ppp := range ppps {
		if !ppp.IsActive {
			continue
		}

		pp, err := apiClient.GetPaymentProvider(telegramID, ppp.PaymentProviderID)
		if err != nil {
			return nil
		}
		if !pp.IsActive {
			continue
		}

		data := append(subscriptionID[:], ppp.PaymentProviderID[:]...)
		button := tu.InlineKeyboardButton(pp.Name + " | " + ppp.Price.String() + " " + ppp.Currency)
		button.CallbackData = string(util.CreateRenewalOrder) + base64.RawURLEncoding.EncodeToString(data)
		rows = append(rows, tu.InlineKeyboardRow(button))
	}

	if len(rows) == 0 {
		return nil
	}

	return tu.InlineKeyboard(rows...)
}
