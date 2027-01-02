package keyboards

import (
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/util"
	"github.com/xueaaaa/mikata-vpn/internal/service/plan"
)

func PlansKeyboard(plans []plan.Plan) *telego.InlineKeyboardMarkup {
	if len(plans) == 0 {
		return nil
	}
	rows := make([][]telego.InlineKeyboardButton, 0, len(plans))
	for _, p := range plans {
		name := p.Name
		if p.IsTrial {
			if p.IsActive {
				name = "🟢 " + name
			} else {
				name = "⚪ " + name
			}
		}
		button := Button(name, util.Plan, "view", p.ID.String())
		rows = append(rows, tu.InlineKeyboardRow(button))
	}
	return tu.InlineKeyboard(rows...)
}
