package subscription

import (
	"context"
	"log"
	"time"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/remnawave"
	"github.com/xueaaaa/mikata-vpn/internal/repository/order"
	"github.com/xueaaaa/mikata-vpn/internal/repository/plan"
	"github.com/xueaaaa/mikata-vpn/internal/repository/subscription"
	"github.com/xueaaaa/mikata-vpn/internal/repository/user"
	"github.com/xueaaaa/mikata-vpn/internal/service/notification"
	order2 "github.com/xueaaaa/mikata-vpn/internal/service/order"
)

type SubscriptionService interface {
	Get(ctx context.Context, ID uuid.UUID) (Subscription, error)
	GetAll(ctx context.Context) ([]Subscription, error)
	GetForUser(ctx context.Context, userID uuid.UUID) ([]Subscription, error)
	GetByOrder(ctx context.Context, orderID uuid.UUID) (Subscription, error)
	CreateRenewalOrder(
		ctx context.Context,
		userID uuid.UUID,
		subscriptionID uuid.UUID,
		paymentProviderID uuid.UUID,
	) (uuid.UUID, error)
	CreateTrial(ctx context.Context, telegramID int64) (uuid.UUID, error)
	Fulfill(ctx context.Context, orderID uuid.UUID) error
	BlockForUser(ctx context.Context, userID uuid.UUID, blocked bool) error
	MonitorExpiring(ctx context.Context, noticeTime time.Duration)
	MonitorExpired(ctx context.Context)
	MonitorUnfulfilled(ctx context.Context)
}

type subscriptionService struct {
	notificationService    notification.NotificationService
	subscriptionRepository subscription.SubscriptionRepository
	orderRepository        order.OrderRepository
	planRepository         plan.PlanRepository
	userRepository         user.UserRepository
	remnawaveClient        *remnawave.Client
}

func NewService(
	notificationService notification.NotificationService,
	subscriptionRepository subscription.SubscriptionRepository,
	orderRepository order.OrderRepository,
	planRepository plan.PlanRepository,
	userRepository user.UserRepository,
	remnawaveClient *remnawave.Client,
) SubscriptionService {
	return &subscriptionService{
		notificationService:    notificationService,
		subscriptionRepository: subscriptionRepository,
		orderRepository:        orderRepository,
		planRepository:         planRepository,
		userRepository:         userRepository,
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

func (s *subscriptionService) GetAll(ctx context.Context) ([]Subscription, error) {
	dbModels, err := s.subscriptionRepository.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	subs := make([]Subscription, len(dbModels))
	for i, v := range dbModels {
		subs[i] = toSubscription(v)
	}

	return subs, nil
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

func (s *subscriptionService) CreateTrial(ctx context.Context, telegramID int64) (uuid.UUID, error) {
	trialPlan, err := s.planRepository.GetTrial(ctx)
	if err != nil {
		return uuid.Nil(), err
	}

	u, err := s.userRepository.Get(ctx, telegramID)
	if err != nil {
		return uuid.Nil(), err
	}

	used, err := s.userRepository.UsedTrial(ctx, u.ID)
	if err != nil {
		return uuid.Nil(), err
	}

	if used {
		return uuid.Nil(), errors.ErrTrialAlreadyUsed
	}

	trafficLimitGB := 0
	if trialPlan.TrafficLimitGB != nil {
		trafficLimitGB = *trialPlan.TrafficLimitGB
	}

	expiresAt := time.Now().AddDate(0, 0, trialPlan.DurationDays)

	remnawaveID, subscriptionURL, err := s.remnawaveClient.CreateUser(
		uuid.New(),
		trafficLimitGB,
		expiresAt,
		telegramID,
		trialPlan.DevicesSupported,
	)
	if err != nil {
		return uuid.Nil(), err
	}

	return s.subscriptionRepository.CreateTrial(
		ctx,
		u.ID,
		trialPlan.ID,
		remnawaveID,
		subscriptionURL,
		expiresAt,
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

	if o.PaidAt == nil || o.Status != int(order2.OrderPaid) || o.RemnawaveSyncedAt != nil {
		return nil
	}

	if o.SubscriptionID == nil {
		if err = s.create(ctx, o); err != nil {
			return err
		}
	} else {
		if err = s.renew(ctx, o); err != nil {
			return err
		}
	}

	marked, err := s.orderRepository.MarkSynced(ctx, o.ID)
	if err != nil || !marked {
		return err
	}

	_, _ = s.notificationService.Create(
		ctx,
		[]uuid.UUID{o.UserID},
		notification.SubscriptionProcessed,
		o.ID.String(),
		time.Now(),
	)

	return nil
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

func (s *subscriptionService) MonitorExpiring(ctx context.Context, noticeTime time.Duration) {
	lastCheck := time.Now()
	t := time.NewTicker(1 * time.Minute)
	defer t.Stop()

loop:
	for {
		select {
		case <-t.C:
			subs, err := s.GetAll(ctx)
			if err != nil {
				continue loop
			}

			now := time.Now()
			for _, v := range subs {
				if v.ExpiresAt == nil {
					continue
				}

				notifyAt := v.ExpiresAt.Add(-noticeTime)
				if notifyAt.After(lastCheck) && !notifyAt.After(now) && v.ExpiresAt.After(now) {
					_, _ = s.notificationService.Create(
						ctx,
						[]uuid.UUID{v.UserID},
						notification.ApproachingPayment,
						noticeTime.String(),
						now,
					)
				}
			}
			lastCheck = now
		case <-ctx.Done():
			break loop
		}
	}
}

func (s *subscriptionService) MonitorExpired(ctx context.Context) {
	lastCheck := time.Now()
	t := time.NewTicker(1 * time.Minute)
	defer t.Stop()

loop:
	for {
		select {
		case <-t.C:
			subs, err := s.GetAll(ctx)
			if err != nil {
				continue loop
			}

			now := time.Now()
			for _, v := range subs {
				if v.ExpiresAt == nil {
					continue
				}

				if v.ExpiresAt.After(lastCheck) && !v.ExpiresAt.After(now) {
					_, _ = s.notificationService.Create(
						ctx,
						[]uuid.UUID{v.UserID},
						notification.SubscriptionExpired,
						"",
						now,
					)
				}
			}
			lastCheck = now
		case <-ctx.Done():
			break loop
		}
	}
}

func (s *subscriptionService) MonitorUnfulfilled(ctx context.Context) {
	t := time.NewTicker(1 * time.Minute)
	defer t.Stop()

	for {
		select {
		case <-t.C:
			orders, err := s.orderRepository.GetUnsynced(ctx)
			if err != nil {
				log.Printf("get unsynced orders: %v", err)
				continue
			}

			for _, o := range orders {
				if ctx.Err() != nil {
					return
				}
				if err := s.Fulfill(ctx, o.ID); err != nil {
					log.Printf("fulfill order %s: %v", o.ID, err)
				}
			}
		case <-ctx.Done():
			return
		}
	}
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
