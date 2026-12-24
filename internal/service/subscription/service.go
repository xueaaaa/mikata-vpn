package subscription

import (
	"context"
	"time"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/remnawave"
	"github.com/xueaaaa/mikata-vpn/internal/repository/order"
	"github.com/xueaaaa/mikata-vpn/internal/repository/subscription"
	order2 "github.com/xueaaaa/mikata-vpn/internal/service/order"
)

type SubscriptionService interface {
	Get(ctx context.Context, ID uuid.UUID) (Subscription, error)
	GetForUser(ctx context.Context, userID uuid.UUID) ([]Subscription, error)
	GetByOrder(ctx context.Context, orderID uuid.UUID) (Subscription, error)
	CreateRenewalOrder(
		ctx context.Context,
		userID uuid.UUID,
		subscriptionID uuid.UUID,
		paymentProviderID uuid.UUID,
	) (uuid.UUID, error)
	Fulfill(ctx context.Context, orderID uuid.UUID) error
	BlockForUser(ctx context.Context, userID uuid.UUID, blocked bool) error
}

type subscriptionService struct {
	subscriptionRepository subscription.SubscriptionRepository
	orderRepository        order.OrderRepository
	remnawaveClient        *remnawave.Client
}

func NewService(
	subscriptionRepository subscription.SubscriptionRepository,
	orderRepository order.OrderRepository,
	remnawaveClient *remnawave.Client,
) SubscriptionService {
	return &subscriptionService{
		subscriptionRepository: subscriptionRepository,
		orderRepository:        orderRepository,
		remnawaveClient:        remnawaveClient,
	}
}

func (s *subscriptionService) Get(ctx context.Context, ID uuid.UUID) (Subscription, error) {
	dbModel, err := s.subscriptionRepository.Get(ctx, ID)
	if err != nil {
		return Subscription{}, err
	}

	return toSubscription(dbModel), nil
}

func (s *subscriptionService) GetForUser(ctx context.Context, userID uuid.UUID) ([]Subscription, error) {
	dbModels, err := s.subscriptionRepository.GetForUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	subs := make([]Subscription, len(dbModels))
	for i, v := range dbModels {
		subs[i] = toSubscription(v)
	}

	return subs, nil
}

func (s *subscriptionService) GetByOrder(ctx context.Context, orderID uuid.UUID) (Subscription, error) {
	dbModel, err := s.subscriptionRepository.GetByOrder(ctx, orderID)
	if err != nil {
		return Subscription{}, err
	}

	return toSubscription(dbModel), nil
}

func (s *subscriptionService) CreateRenewalOrder(
	ctx context.Context,
	userID uuid.UUID,
	subscriptionID uuid.UUID,
	paymentProviderID uuid.UUID,
) (uuid.UUID, error) {
	sub, err := s.subscriptionRepository.Get(ctx, subscriptionID)
	if err != nil {
		return uuid.Nil(), err
	}

	if sub.UserID != userID {
		return uuid.Nil(), errors.ErrSubscriptionNotFound
	}

	if sub.RemnawaveID == nil || sub.URL == nil {
		return uuid.Nil(), errors.ErrOrderOptionUnavailable
	}

	return s.orderRepository.Create(
		ctx,
		userID,
		sub.PlanID,
		paymentProviderID,
		&subscriptionID,
	)
}
func (s *subscriptionService) Fulfill(
	ctx context.Context,
	orderID uuid.UUID,
) error {
	o, err := s.orderRepository.Get(ctx, orderID)
	if err != nil {
		return err
	}

	if o.PaidAt == nil || o.Status != int(order2.OrderPaid) {
		return nil
	}

	if o.SubscriptionID == nil {
		return s.create(ctx, o)
	}

	return s.renew(ctx, o)
}

func (s *subscriptionService) BlockForUser(
	ctx context.Context,
	userID uuid.UUID,
	blocked bool,
) error {
	subs, err := s.subscriptionRepository.GetForUser(ctx, userID)
	if err != nil {
		return err
	}

	for _, sub := range subs {
		if sub.RemnawaveID == nil {
			continue
		}

		if blocked {
			err = s.remnawaveClient.DisableUser(*sub.RemnawaveID)
		} else {
			err = s.remnawaveClient.EnableUser(*sub.RemnawaveID)
		}

		if err != nil {
			return err
		}
	}

	return nil
}

func (s *subscriptionService) create(
	ctx context.Context,
	o order.Order,
) error {
	var trafficLimitGB int
	if o.TrafficLimitGB != nil {
		trafficLimitGB = *o.TrafficLimitGB
	}

	expiresAt := o.PaidAt.AddDate(0, 0, o.DurationDays)

	remnawaveID, subscriptionURL, err := s.remnawaveClient.CreateUser(
		o.ID,
		trafficLimitGB,
		expiresAt,
		o.TelegramID,
		o.DevicesSupported,
	)
	if err != nil {
		return err
	}

	_, err = s.subscriptionRepository.Create(
		ctx,
		o.ID,
		remnawaveID,
		subscriptionURL,
		expiresAt,
	)

	return err
}

func (s *subscriptionService) renew(
	ctx context.Context,
	o order.Order,
) error {
	sub, err := s.subscriptionRepository.Get(ctx, *o.SubscriptionID)
	if err != nil {
		return err
	}

	if sub.RemnawaveID == nil {
		return errors.ErrSubscriptionNotFound
	}

	var expiresAt time.Time

	if o.SubscriptionAppliedAt == nil {
		expiresAt, err = s.subscriptionRepository.Renew(ctx, o.ID)
		if err != nil {
			return err
		}
	} else {
		if sub.ExpiresAt == nil {
			return errors.ErrSubscriptionNotFound
		}

		expiresAt = *sub.ExpiresAt
	}

	return s.remnawaveClient.UpdateExpiration(
		*sub.RemnawaveID,
		expiresAt,
	)
}

func toSubscription(s subscription.Subscription) Subscription {
	return Subscription{
		ID:        s.ID,
		UserID:    s.UserID,
		PlanID:    s.PlanID,
		URL:       s.URL,
		ExpiresAt: s.ExpiresAt,
		CreatedAt: s.CreatedAt,
	}
}
