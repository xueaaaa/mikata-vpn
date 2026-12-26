package notification

import (
	"context"
	"time"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/repository/notification"
)

type NotificationService interface {
	Create(
		ctx context.Context,
		userIDs []uuid.UUID,
		_type NotificationType,
		message string,
		sendAt time.Time,
	) (uuid.UUID, error)
	GetUnsent(ctx context.Context) ([]Notification, error)
	Get(ctx context.Context, ID uuid.UUID) (Notification, error)
	MarkSent(ctx context.Context, notificationID uuid.UUID, userID uuid.UUID) error
}

type notificationsService struct {
	repository notification.NotificationRepository
}

func NewService(
	repository notification.NotificationRepository,
) NotificationService {
	return &notificationsService{
		repository: repository,
	}
}

func (s *notificationsService) Create(ctx context.Context, userIDs []uuid.UUID, _type NotificationType, message string, sendAt time.Time) (uuid.UUID, error) {
	return s.repository.Create(ctx, userIDs, int(_type), message, sendAt)
}

func (s *notificationsService) GetUnsent(ctx context.Context) ([]Notification, error) {
	dbModels, err := s.repository.GetUnsent(ctx)
	if err != nil {
		return nil, err
	}

	notifications := make([]Notification, len(dbModels))
	for i, n := range dbModels {
		notifications[i] = toNotification(n)
	}

	return notifications, nil
}

func (s *notificationsService) Get(ctx context.Context, ID uuid.UUID) (Notification, error) {
	dbModel, err := s.repository.Get(ctx, ID)
	if err != nil {
		return Notification{}, err
	}

	return toNotification(dbModel), nil
}

func (s *notificationsService) MarkSent(ctx context.Context, notificationID uuid.UUID, userID uuid.UUID) error {
	return s.repository.MarkSent(ctx, notificationID, userID)
}

func toNotification(n notification.Notification) Notification {
	recipients := make([]NotificationRecipient, len(n.Recipients))
	for j, r := range n.Recipients {
		recipients[j] = NotificationRecipient{
			NotificationID: r.NotificationID,
			UserID:         r.UserID,
			TelegramID:     r.TelegramID,
			SentAt:         r.SentAt,
		}
	}

	return Notification{
		ID:         n.ID,
		Recipients: recipients,
		Type:       NotificationType(n.Type),
		Message:    n.Message,
		CreatedAt:  n.CreatedAt,
		SendAt:     n.SendAt,
	}
}
