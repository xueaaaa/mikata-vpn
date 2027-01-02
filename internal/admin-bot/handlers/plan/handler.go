package plan

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"uuid"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/api_client"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/keyboards"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/util"
)

type PlanHandler struct {
	apiClient *api_client.APIClient
}

func NewHandler(apiClient *api_client.APIClient) *PlanHandler {
	return &PlanHandler{apiClient: apiClient}
}

func (h *PlanHandler) View(ctx *th.Context, update telego.Update) error {
	admin, loc := util.Details(update)
	action, raw := util.Action(update, util.Plan)
	id, err := util.ID(raw)
	if err != nil {
		return err
	}
	item, err := h.apiClient.GetPlan(admin, id)
	if err != nil {
		return err
	}
	switch action {
	case "delete":
		text := loc.Template("confirm_delete", map[string]any{"ID": raw})
		return util.Reply(ctx, update, text, keyboards.ConfirmKeyboard(loc, util.Plan, raw))
	case "confirm":
		err = h.apiClient.DeletePlan(admin, id)
	case "enable", "disable":
		err = h.apiClient.ChangePlanActive(admin, id, action == "enable")
		var response api_client.ResponseError
		if item.IsTrial && action == "enable" && errors.As(err, &response) && response.StatusCode == http.StatusConflict {
			return util.Reply(ctx, update, loc.Text("trial_conflict"), nil)
		}
	case "view":
		keyboard := keyboards.ActionsKeyboard(loc, util.Plan, raw, item.IsActive)
		data := map[string]any{"Item": item}
		data["Duration"] = loc.Plural("days", int(item.Duration/(24*time.Hour)))
		if item.IsTrial {
			return util.Reply(ctx, update, loc.Template("plan", data), keyboard)
		}
		prices, err := h.apiClient.GetPlanPaymentProviders(admin, id)
		if err != nil {
			return err
		}
		for _, p := range prices {
			button := keyboards.Button(p.Price.String()+" "+p.Currency, util.Price, "view", p.ID.String())
			keyboard.InlineKeyboard = append(keyboard.InlineKeyboard, []telego.InlineKeyboardButton{button})
		}
		return util.Reply(ctx, update, loc.Template("plan", data), keyboard)
	default:
		return util.ErrInvalidInput
	}
	if err != nil {
		return err
	}
	if action != "confirm" {
		return util.Reply(ctx, update, loc.Text("saved"), keyboards.ViewKeyboard(loc, util.Plan, raw))
	}
	return util.Reply(ctx, update, loc.Text("saved"), nil)
}

func (h *PlanHandler) Create(ctx *th.Context, update telego.Update) error {
	return h.create(ctx, update, false)
}

func (h *PlanHandler) CreateTrial(ctx *th.Context, update telego.Update) error {
	return h.create(ctx, update, true)
}

func (h *PlanHandler) create(ctx *th.Context, update telego.Update, trial bool) error {
	admin, loc := util.Details(update)
	parts := strings.SplitN(util.Arguments(update), "|", 5)
	if len(parts) < 4 {
		return util.ErrInvalidInput
	}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	days, err := util.Number(parts[1])
	if err != nil {
		return err
	}
	devices, err := util.Number(parts[2])
	if err != nil {
		return err
	}
	traffic, err := trafficLimit(parts[3])
	if err != nil {
		return err
	}
	var description *string
	if len(parts) == 5 {
		description = &parts[4]
	}
	var id uuid.UUID
	if trial {
		id, err = h.apiClient.CreateTrial(admin, parts[0], description, devices, traffic, days)
	} else {
		id, err = h.apiClient.CreatePlan(admin, parts[0], description, devices, traffic, days, false)
	}
	if err != nil {
		return err
	}
	return util.Reply(ctx, update, loc.Template("created", map[string]any{"ID": id}), keyboards.ViewKeyboard(loc, util.Plan, id.String()))
}

func (h *PlanHandler) Edit(ctx *th.Context, update telego.Update) error {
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
	value = strings.TrimSpace(value)
	if value == "" {
		return util.ErrInvalidInput
	}
	switch field {
	case "name":
		err = h.apiClient.ChangePlanName(admin, id, value)
	case "description":
		var description *string
		if value != "-" {
			description = &value
		}
		err = h.apiClient.ChangePlanDescription(admin, id, description)
	case "traffic":
		traffic, e := trafficLimit(value)
		if e != nil {
			return e
		}
		err = h.apiClient.ChangePlanTraffic(admin, id, traffic)
	case "days", "devices":
		n, e := util.Number(value)
		if e != nil {
			return e
		}
		if field == "days" {
			err = h.apiClient.ChangePlanDuration(admin, id, n)
		} else {
			err = h.apiClient.ChangePlanDevices(admin, id, n)
		}
	default:
		return util.ErrInvalidInput
	}
	if err != nil {
		return err
	}
	return util.Reply(ctx, update, loc.Text("saved"), nil)
}

func trafficLimit(value string) (*int, error) {
	if value == "-" {
		return nil, nil
	}
	n, err := util.Number(value)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (h *PlanHandler) Trials(ctx *th.Context, update telego.Update) error {
	admin, loc := util.Details(update)
	trials, err := h.apiClient.GetAllTrials(admin)
	if err != nil {
		return err
	}
	text := loc.Text("trials")
	if len(trials) == 0 {
		text = loc.Text("trials_empty") + "\n\n" + text
	}
	return util.Reply(ctx, update, text, keyboards.PlansKeyboard(trials))
}

func (h *PlanHandler) ViewAll(ctx *th.Context, update telego.Update) error {
	admin, loc := util.Details(update)
	plans, err := h.apiClient.GetPlans(admin)
	if err != nil {
		return err
	}
	return util.Reply(ctx, update, loc.Text("plans"), keyboards.PlansKeyboard(plans))
}
