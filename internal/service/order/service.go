package order

import (
	"context"
	"uuid"

	"github.com/shopspring/decimal"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/repository/order"
)

type OrderService interface {
	Create(
		ctx context.Context,
		userID uuid.UUID,
		planID uuid.UUID,
		price decimal.Decimal,
		currency string,
		devicesSupported int,
		trafficLimitGB *int,
		durationDays int,
	) (uuid.UUID, error)
	Get(ctx context.Context, ID uuid.UUID) (Order, error)
	GetForUser(ctx context.Context, userID uuid.UUID) ([]Order, error)
}

type orderService struct {
	repository order.OrderRepository
}

func NewService(repository order.OrderRepository) OrderService {
	return &orderService{
		repository: repository,
	}
}

func (s *orderService) Create(
	ctx context.Context,
	userID uuid.UUID,
	planID uuid.UUID,
	price decimal.Decimal,
	currency string,
	devicesSupported int,
	trafficLimitGB *int,
	durationDays int,
) (uuid.UUID, error) {
	if price.IsNegative() {
		return uuid.Nil(), errors.ErrNegativeOrderPrice
	}
	if devicesSupported <= 0 {
		return uuid.Nil(), errors.ErrInvalidDevicesCount
	}
	if trafficLimitGB != nil && *trafficLimitGB <= 0 {
		return uuid.Nil(), errors.ErrInvalidTrafficLimit
	}
	if durationDays <= 0 {
		return uuid.Nil(), errors.ErrInvalidDurationDays
	}

	return s.repository.Create(ctx, userID, planID, price, currency, devicesSupported, trafficLimitGB, durationDays)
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

func toOrder(m order.Order) Order {
	return Order{
		ID:               m.ID,
		UserID:           m.UserID,
		PlanID:           m.PlanID,
		Price:            m.Price,
		Currency:         m.Currency,
		DevicesSupported: m.DevicesSupported,
		TrafficLimitGB:   m.TrafficLimitGB,
		DurationDays:     m.DurationDays,
		Status:           OrderStatus(m.Status),
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
		PaidAt:           m.PaidAt,
	}
}
