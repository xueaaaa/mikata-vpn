package bot

import (
	"strings"
	"testing"

	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/service/notification"
)

func TestPaymentReminder(t *testing.T) {
	loc := locales.Get("ru")
	for duration, want := range map[string]string{
		"24h":     "1 день",
		"48h":     "2 дня",
		"5h":      "5 часов",
		"11m":     "11 минут",
		"21m":     "21 минута",
		"invalid": loc.Text("subscription_expiring"),
	} {
		msg := notification.Notification{Type: notification.ApproachingPayment, Message: duration}
		if text := notificationText(loc, msg); !strings.Contains(text, want) {
			t.Errorf("%s: expected %q in %q", duration, want, text)
		}
	}
}
