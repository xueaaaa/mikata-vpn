package keyboards

import (
	"slices"

	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/bot/api_client"
	"github.com/xueaaaa/mikata-vpn/internal/bot/util"
	"github.com/xueaaaa/mikata-vpn/internal/service/plan"
)

func PlansKeyboard(apiClient *api_client.APIClient, telegramID int64) *telego.InlineKeyboardMarkup {
	plans, err := apiClient.GetPlans(telegramID)
	if err != nil {
		return nil
	}

	plans = slices.DeleteFunc(plans, func(p plan.Plan) bool {
		return !p.IsActive
	})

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
