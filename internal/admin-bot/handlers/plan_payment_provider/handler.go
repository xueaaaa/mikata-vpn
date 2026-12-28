package plan_payment_provider

import (
	"strings"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	"github.com/shopspring/decimal"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/api_client"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/keyboards"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/util"
)

type PlanPaymentProviderHandler struct {
	apiClient *api_client.APIClient
}

func NewHandler(apiClient *api_client.APIClient) *PlanPaymentProviderHandler {
	return &PlanPaymentProviderHandler{apiClient: apiClient}
}

func (h *PlanPaymentProviderHandler) View(ctx *th.Context, update telego.Update) error {
	admin, loc := util.Details(update)
	action, raw := util.Action(update, util.Price)
	id, err := util.ID(raw)
	if err != nil {
		return err
	}
	item, err := h.apiClient.GetPlanPaymentProvider(admin, id)
	if err != nil {
		return err
	}
	switch action {
	case "delete":
		text := loc.Template("confirm_delete", map[string]any{"ID": raw})
		return util.Reply(ctx, update, text, keyboards.ConfirmKeyboard(loc, util.Price, raw))
	case "confirm":
		err = h.apiClient.DeletePlanPaymentProvider(admin, id)
	case "enable", "disable":
		err = h.apiClient.ChangePlanPaymentProviderActive(admin, id, action == "enable")
	case "view":
		keyboard := keyboards.ActionsKeyboard(loc, util.Price, raw, item.IsActive)
		data := map[string]any{"Item": item}
		keyboard.InlineKeyboard = append(keyboard.InlineKeyboard, []telego.InlineKeyboardButton{
			keyboards.Button(loc.Text("provider_button"), util.Provider, "view", item.PaymentProviderID.String()),
			keyboards.Button(loc.Text("plan_button"), util.Plan, "view", item.PlanID.String()),
		})
		return util.Reply(ctx, update, loc.Template("price", data), keyboard)
	default:
		return util.ErrInvalidInput
	}
	if err != nil {
		return err
	}
	if action != "confirm" {
		return util.Reply(ctx, update, loc.Text("saved"), keyboards.ViewKeyboard(loc, util.Price, raw))
	}
	return util.Reply(ctx, update, loc.Text("saved"), nil)
}

func (h *PlanPaymentProviderHandler) Create(ctx *th.Context, update telego.Update) error {
	admin, loc := util.Details(update)
	parts := strings.Fields(util.Arguments(update))
	if len(parts) != 4 {
		return util.ErrInvalidInput
	}
	planID, err := util.ID(parts[0])
	if err != nil {
		return err
	}
	providerID, err := util.ID(parts[1])
	if err != nil {
		return err
	}
	price, err := parsePrice(parts[2])
	if err != nil {
		return util.ErrInvalidInput
	}
	id, err := h.apiClient.CreatePlanPaymentProvider(admin, planID, providerID, price, strings.ToUpper(parts[3]), false)
	if err != nil {
		return err
	}
	return util.Reply(ctx, update, loc.Template("created", map[string]any{"ID": id}), keyboards.ViewKeyboard(loc, util.Price, id.String()))
}

func (h *PlanPaymentProviderHandler) Edit(ctx *th.Context, update telego.Update) error {
	admin, loc := util.Details(update)
	raw, args, _ := strings.Cut(util.Arguments(update), " ")
	args = strings.TrimSpace(args)
	if args == "" {
		return util.ErrInvalidInput
	}
	id, err := util.ID(raw)
	if err != nil {
		return err
	}
	field, value, _ := strings.Cut(args, " ")
	switch field {
	case "price":
		price, e := parsePrice(value)
		if e != nil {
			return util.ErrInvalidInput
		}
		err = h.apiClient.ChangePrice(admin, id, price)
	case "currency":
		err = h.apiClient.ChangeCurrency(admin, id, strings.ToUpper(value))
	default:
		return util.ErrInvalidInput
	}
	if err != nil {
		return err
	}
	return util.Reply(ctx, update, loc.Text("saved"), nil)
}

func parsePrice(value string) (decimal.Decimal, error) {
	if strings.ContainsAny(value, "eE") {
		return decimal.Zero, util.ErrInvalidInput
	}
	price, err := decimal.NewFromString(value)
	if err != nil || !price.IsPositive() {
		return decimal.Zero, util.ErrInvalidInput
	}
	return price, nil
}
