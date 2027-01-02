package bot

import (
	"strings"
	"testing"

	"github.com/mymmrac/telego"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/keyboards"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/admin-bot/util"
	"github.com/xueaaaa/mikata-vpn/internal/service/plan"
)

func TestAllowed(t *testing.T) {
	b := &Bot{}
	b.cfg.DefaultAdmin.TelegramID = 42
	admin := telego.User{ID: 42}
	other := telego.User{ID: 43}
	chat := telego.Chat{ID: 42, Type: "private"}
	message := &telego.Message{Chat: chat, From: &admin}
	group := &telego.Message{Chat: telego.Chat{ID: -42, Type: "group"}, From: &admin}
	for _, tc := range []struct {
		update  telego.Update
		allowed bool
	}{
		{telego.Update{}, false},
		{telego.Update{Message: message}, true},
		{telego.Update{Message: group}, false},
		{telego.Update{Message: &telego.Message{Chat: chat, From: &other}}, false},
		{telego.Update{CallbackQuery: &telego.CallbackQuery{From: admin, Message: message}}, true},
		{telego.Update{CallbackQuery: &telego.CallbackQuery{From: admin, Message: group}}, false},
		{telego.Update{CallbackQuery: &telego.CallbackQuery{From: other, Message: message}}, false},
		{telego.Update{CallbackQuery: &telego.CallbackQuery{From: admin}}, false},
	} {
		if b.allowed(tc.update) != tc.allowed {
			t.Errorf("unexpected access for %+v", tc.update)
		}
	}
}

func TestTrialMenu(t *testing.T) {
	loc := locales.Get("ru")
	if !strings.Contains(loc.Text("trials"), "/new_trial") || loc.Text("trials_button") == "" ||
		loc.Text("trial_conflict") == "" || loc.Text("trials_empty") == "" {
		t.Fatal("missing trial instructions")
	}
	items := []plan.Plan{{Name: "A", IsTrial: true, IsActive: true}, {Name: "B", IsTrial: true}, {Name: "C"}}
	rows := keyboards.PlansKeyboard(items).InlineKeyboard
	for i, want := range []string{"🟢 A", "⚪ B", "C"} {
		if rows[i][0].Text != want {
			t.Errorf("button %d: %s", i, rows[i][0].Text)
		}
	}
}

func TestPlanKeyboard(t *testing.T) {
	loc := locales.Get("ru")
	id := "11111111-1111-4111-8111-111111111111"
	for _, prefix := range []util.CallbackDataPrefix{util.Plan, util.Provider, util.Price} {
		keyboard := keyboards.ConfirmKeyboard(loc, prefix, id)
		for i, button := range keyboard.InlineKeyboard[0] {
			update := telego.Update{CallbackQuery: &telego.CallbackQuery{Data: button.CallbackData}}
			action, raw := util.Action(update, prefix)
			if len(button.CallbackData) > 64 || raw != id || action != []string{"confirm", "cancel"}[i] {
				t.Fatal(button.CallbackData)
			}
		}
	}
	days := loc.Plural("days", 21)
	if days != "21 день" {
		t.Fatal(days)
	}
	text := loc.Template("plan", map[string]any{"Item": plan.Plan{Name: "Test"}, "Duration": days})
	if text == "" {
		t.Fatal("empty plan")
	}
}
