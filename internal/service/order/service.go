package order

import (
	"context"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/remnawave"
	"github.com/xueaaaa/mikata-vpn/internal/repository/order"
)

type OrderService interface {
	Create(
		ctx context.Context,
		userID uuid.UUID,
		planID uuid.UUID,
		paymentProviderID uuid.UUID,
	) (uuid.UUID, error)
	Get(ctx context.Context, ID uuid.UUID) (Order, error)
	GetForUser(ctx context.Context, userID uuid.UUID) ([]Order, error)
	Fulfill(ctx context.Context, orderID uuid.UUID) error
}

type orderService struct {
	repository      order.OrderRepository
	remnawaveClient *remnawave.Client
}

func NewService(repository order.OrderRepository, remnawaveClient *remnawave.Client) OrderService {
	return &orderService{
		repository:      repository,
		remnawaveClient: remnawaveClient,
	}
}

func (s *orderService) Create(
	ctx context.Context,
	userID uuid.UUID,
	planID uuid.UUID,
	paymentProviderID uuid.UUID,
) (uuid.UUID, error) {
	return s.repository.Create(ctx, userID, planID, paymentProviderID)
}

func (s *orderService) Get(ctx context.Context, ID uuid.UUID) (Order, error) {
	dbModel, err := s.repository.Get(ctx, ID)
	if err != nil {
		return Order{}, err
	}

	return toOrder(dbModel), nil
}

func (s *orderService) GetForUser(ctx context.Context, userID uuid.UUID) ([]Order, error) {
	dbModels, err := s.repository.GetForUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	domains := make([]Order, len(dbModels))
	for i, m := range dbModels {
		domains[i] = toOrder(m)
	}

	return domains, nil
}

func (s *orderService) Fulfill(ctx context.Context, orderID uuid.UUID) error {
	o, err := s.repository.Get(ctx, orderID)
	if err != nil {
		return err
	}
	if o.SubscriptionURL != nil || o.PaidAt == nil {
		return nil
	}

	var trafficLimitGB int
	if o.TrafficLimitGB != nil {
		trafficLimitGB = *o.TrafficLimitGB
	}

	remnawaveID, subscriptionURL, err := s.remnawaveClient.CreateUser(
		o.ID,
		trafficLimitGB,
		o.PaidAt.AddDate(0, 0, o.DurationDays),
		o.TelegramID,
		o.DevicesSupported,
	)
	if err != nil {
		return err
	}

	return s.repository.SaveSubscription(ctx, o.ID, remnawaveID, subscriptionURL)
}

func toOrder(m order.Order) Order {
	return Order{
		ID:                m.ID,
		UserID:            m.UserID,
		PlanID:            m.PlanID,
		PaymentProviderID: m.PaymentProviderID,
		Price:             m.Price,
		Currency:          m.Currency,
		DevicesSupported:  m.DevicesSupported,
		TrafficLimitGB:    m.TrafficLimitGB,
		DurationDays:      m.DurationDays,
		Status:            OrderStatus(m.Status),
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
		PaidAt:            m.PaidAt,
		SubscriptionURL:   m.SubscriptionURL,
	}
}
