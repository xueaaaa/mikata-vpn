package keyboards

import (
	"testing"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/bot/locales"
	"github.com/xueaaaa/mikata-vpn/internal/bot/util"
)

func TestTrialMenu(t *testing.T) {
	loc := locales.Get("ru")
	for _, used := range []bool{false, true} {
		rows := DefaultKeyboard(loc, used).Keyboard
		var trials, purchases int
		for _, row := range rows {
			for _, button := range row {
				switch button.Text {
				case loc.Text("trial_button"):
					trials++
				case loc.Text("buy_button"):
					purchases++
				}
			}
		}
		if purchases != 1 || (used && trials != 0) || (!used && trials != 1) {
			t.Errorf("used=%t: trial buttons=%d, buy buttons=%d", used, trials, purchases)
		}
	}
	rows := TrialKeyboard(loc).InlineKeyboard
	if len(rows) != 1 || len(rows[0]) != 1 || rows[0][0].CallbackData != string(util.ActivateTrial) {
		t.Fatalf("unexpected activation keyboard: %+v", rows)
	}
}

func TestSubscriptionActions(t *testing.T) {
	loc := locales.Get("ru")
	id := uuid.New()
	const url = "https://vpn.test/subscription"
	for _, trial := range []bool{false, true} {
		rows := SubscriptionKeyboard(loc, id, url, trial).InlineKeyboard
		var renew, copyLink, openLink bool
		for _, row := range rows {
			for _, button := range row {
				if button.CallbackData == string(util.RenewSubscription)+id.String() {
					renew = true
				}
				if button.CopyText != nil && button.CopyText.Text == url {
					copyLink = true
				}
				if button.URL == url {
					openLink = true
				}
			}
		}
		if renew != !trial || !copyLink || !openLink {
			t.Errorf("trial=%t: renew=%t, copy=%t, open=%t", trial, renew, copyLink, openLink)
		}
	}
}
