package keyboards

import (
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/api_client"
	"github.com/xueaaaa/mikata-vpn/internal/bot/util"
)

func PlansKeyboard(apiClient *api_client.APIClient, telegramID int64) *telego.InlineKeyboardMarkup {
	plans, err := apiClient.GetPlans(telegramID)
	if err != nil {
		return nil
	}

	buttons := make([]telego.InlineKeyboardButton, len(plans))
	for i, p := range plans {
		buttons[i].Text = p.Name
		buttons[i].CallbackData = string(util.ViewPlan) + p.ID.String()
	}

	rows := make([][]telego.InlineKeyboardButton, 0, len(buttons))
	for _, button := range buttons {
		rows = append(rows, tu.InlineKeyboardRow(button))
	}

	return tu.InlineKeyboard(rows...)
}
