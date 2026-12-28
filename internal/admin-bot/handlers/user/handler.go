package user

import (
	"strconv"
	"strings"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/api_client"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/keyboards"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/util"
)

type UserHandler struct {
	apiClient *api_client.APIClient
}

func NewHandler(apiClient *api_client.APIClient) *UserHandler {
	return &UserHandler{apiClient: apiClient}
}

func (h *UserHandler) View(ctx *th.Context, update telego.Update) error {
	admin, loc := util.Details(update)
	action, raw := util.Action(update, util.User)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 || id == admin {
		return util.ErrInvalidInput
	}
	item, err := h.apiClient.GetUser(admin, id)
	if err != nil {
		return err
	}
	switch action {
	case "delete":
		text := loc.Template("confirm_delete", map[string]any{"ID": raw})
		return util.Reply(ctx, update, text, keyboards.ConfirmKeyboard(loc, util.User, raw))
	case "confirm":
		err = h.apiClient.DeleteUser(admin, id)
	case "block", "unblock":
		err = h.apiClient.BlockUser(admin, id, action == "block")
	case "view":
		keyboard := keyboards.ActionsKeyboard(loc, util.User, raw, item.Blocked)
		data := map[string]any{"Item": item}

		return util.Reply(ctx, update, loc.Template("user", data), keyboard)
	default:
		return util.ErrInvalidInput
	}
	if err != nil {
		return err
	}
	if action != "confirm" {
		return util.Reply(ctx, update, loc.Text("saved"), keyboards.ViewKeyboard(loc, util.User, raw))
	}
	return util.Reply(ctx, update, loc.Text("saved"), nil)
}

func (h *UserHandler) Edit(ctx *th.Context, update telego.Update) error {
	admin, loc := util.Details(update)
	raw, args, _ := strings.Cut(util.Arguments(update), " ")
	args = strings.TrimSpace(args)
	if args == "" {
		return util.ErrInvalidInput
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 || id == admin {
		return util.ErrInvalidInput
	}
	err = h.apiClient.ChangeUsername(admin, id, strings.TrimPrefix(args, "@"))
	if err != nil {
		return err
	}
	return util.Reply(ctx, update, loc.Text("saved"), nil)
}
