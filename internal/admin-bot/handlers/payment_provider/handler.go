package payment_provider

import (
	"strings"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/api_client"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/keyboards"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/util"
)

type PaymentProviderHandler struct {
	apiClient *api_client.APIClient
}

func NewHandler(apiClient *api_client.APIClient) *PaymentProviderHandler {
	return &PaymentProviderHandler{apiClient: apiClient}
}

func (h *PaymentProviderHandler) View(ctx *th.Context, update telego.Update) error {
	admin, loc := util.Details(update)
	action, raw := util.Action(update, util.Provider)
	id, err := util.ID(raw)
	if err != nil {
		return err
	}
	item, err := h.apiClient.GetPaymentProvider(admin, id)
	if err != nil {
		return err
	}
	switch action {
	case "delete":
		text := loc.Template("confirm_delete", map[string]any{"ID": raw})
		return util.Reply(ctx, update, text, keyboards.ConfirmKeyboard(loc, util.Provider, raw))
	case "confirm":
		err = h.apiClient.DeletePaymentProvider(admin, item.Code)
	case "enable", "disable":
		err = h.apiClient.ChangePaymentProviderActive(admin, item.Code, action == "enable")
	case "view":
		keyboard := keyboards.ActionsKeyboard(loc, util.Provider, raw, item.IsActive)
		data := map[string]any{"Item": item}

		return util.Reply(ctx, update, loc.Template("provider", data), keyboard)
	default:
		return util.ErrInvalidInput
	}
	if err != nil {
		return err
	}
	if action != "confirm" {
		return util.Reply(ctx, update, loc.Text("saved"), keyboards.ViewKeyboard(loc, util.Provider, raw))
	}
	return util.Reply(ctx, update, loc.Text("saved"), nil)
}

func (h *PaymentProviderHandler) Create(ctx *th.Context, update telego.Update) error {
	admin, loc := util.Details(update)
	code, name, _ := strings.Cut(util.Arguments(update), " ")
	if strings.TrimSpace(name) == "" {
		return util.ErrInvalidInput
	}
	id, err := h.apiClient.CreatePaymentProvider(admin, code, strings.TrimSpace(name), false)
	if err != nil {
		return err
	}
	return util.Reply(ctx, update, loc.Template("created", map[string]any{"ID": id}), keyboards.ViewKeyboard(loc, util.Provider, id.String()))
}

func (h *PaymentProviderHandler) Edit(ctx *th.Context, update telego.Update) error {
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
	item, err := h.apiClient.GetPaymentProvider(admin, id)
	if err != nil {
		return err
	}
	err = h.apiClient.ChangePaymentProviderName(admin, item.Code, args)
	if err != nil {
		return err
	}
	return util.Reply(ctx, update, loc.Text("saved"), nil)
}
