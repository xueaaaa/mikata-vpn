package subscription

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/repository/subscription"
	"github.com/xueaaaa/mikata-vpn/internal/service/notification"
)

type subscriptionRepositoryMock struct {
	subscription.SubscriptionRepository
	subs []subscription.Subscription
}

func (r *subscriptionRepositoryMock) GetAll(ctx context.Context) ([]subscription.Subscription, error) {
	return r.subs, nil
}

type notificationServiceMock struct {
	notification.NotificationService
	mu       sync.Mutex
	messages []notification.Notification
}

func (s *notificationServiceMock) Create(
	ctx context.Context,
	userIDs []uuid.UUID,
	kind notification.NotificationType,
	message string,
	sendAt time.Time,
) (uuid.UUID, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.messages = append(s.messages, notification.Notification{
		Recipients: []notification.NotificationRecipient{{UserID: userIDs[0]}},
		Type:       kind,
		Message:    message,
		SendAt:     sendAt,
	})
	return uuid.Nil(), nil
}

func TestSubscriptionNotifications(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		userID := uuid.UUID{1}
		expiresAt := time.Now().Add(2 * time.Minute)
		expiredAt := time.Now().Add(-time.Minute)
		repo := &subscriptionRepositoryMock{subs: []subscription.Subscription{
			{UserID: userID, ExpiresAt: &expiresAt},
			{UserID: uuid.UUID{2}, ExpiresAt: &expiredAt},
			{UserID: uuid.UUID{3}},
		}}
		notifications := &notificationServiceMock{}
		service := NewService(notifications, repo, nil, nil, nil, nil)
		go service.MonitorExpiring(ctx, time.Minute)
		go service.MonitorExpired(ctx)
		synctest.Wait()

		time.Sleep(3 * time.Minute)
		synctest.Wait()
		messages := notifications.messages
		if len(messages) != 2 {
			t.Fatalf("expected two notifications, got %v", messages)
		}
		if messages[0].Type != notification.ApproachingPayment || messages[0].Message != "1m0s" || !messages[0].SendAt.Equal(expiresAt.Add(-time.Minute)) {
			t.Fatalf("unexpected reminder: %+v", messages[0])
		}
		if messages[1].Type != notification.SubscriptionExpired || !messages[1].SendAt.Equal(expiresAt) {
			t.Fatalf("unexpected expiration: %+v", messages[1])
		}
		for _, msg := range messages {
			if msg.Recipients[0].UserID != userID {
				t.Fatalf("unexpected recipient: %v", msg.Recipients)
			}
		}
	})
}
