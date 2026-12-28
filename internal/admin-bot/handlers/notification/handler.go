package notification

import (
	"strings"
	"time"
	"uuid"

	"github.com/mymmrac/telego"
	th "github.com/mymmrac/telego/telegohandler"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/api_client"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/keyboards"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/util"
	"github.com/xueaaaa/mikata-vpn/internal/service/notification"
)

type NotificationHandler struct {
	apiClient *api_client.APIClient
}

func NewHandler(apiClient *api_client.APIClient) *NotificationHandler {
	return &NotificationHandler{apiClient: apiClient}
}

func (h *NotificationHandler) Create(ctx *th.Context, update telego.Update) error {
	admin, loc := util.Details(update)
	raw, message, _ := strings.Cut(util.Arguments(update), " ")
	message = strings.TrimSpace(message)
	if message == "" {
		return util.ErrInvalidInput
	}
	ids := []uuid.UUID{}
	if raw != "all" {
		for _, value := range strings.Split(raw, ",") {
			id, err := util.ID(value)
			if err != nil {
				return err
			}
			ids = append(ids, id)
		}
	}
	id, err := h.apiClient.CreateNotification(admin, ids, notification.General, message, time.Now().UTC())
	if err != nil {
		return err
	}
	return util.Reply(ctx, update, loc.Template("queued", map[string]any{"ID": id}), nil)
}

func (h *NotificationHandler) View(ctx *th.Context, update telego.Update) error {
	admin, loc := util.Details(update)
	_, raw := util.Action(update, util.Notification)
	id, err := util.ID(raw)
	if err != nil {
		return err
	}
	n, err := h.apiClient.GetNotification(admin, id)
	if err != nil {
		return err
	}
	sent := 0
	for _, recipient := range n.Recipients {
		if recipient.SentAt != nil {
			sent++
		}
	}
	text := loc.Template("notification", map[string]any{"Item": n, "Sent": sent, "Total": len(n.Recipients)})
	return util.Reply(ctx, update, text, nil)
}

func (h *NotificationHandler) ViewAll(ctx *th.Context, update telego.Update) error {
	admin, loc := util.Details(update)
	items, err := h.apiClient.GetUnsent(admin)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return util.Reply(ctx, update, loc.Text("empty"), nil)
	}
	rows := make([][]telego.InlineKeyboardButton, 0, len(items))
	for _, n := range items {
		button := keyboards.Button(n.ID.String(), util.Notification, "view", n.ID.String())
		rows = append(rows, tu.InlineKeyboardRow(button))
	}
	return util.Reply(ctx, update, loc.Text("unsent"), tu.InlineKeyboard(rows...))
}
