package payment

import (
	"context"
	"uuid"

	"github.com/shopspring/decimal"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/repository/payment"
)

type PaymentService interface {
	Create(
		ctx context.Context,
		orderID uuid.UUID,
		paymentMethodID uuid.UUID,
		externalPaymentID *string,
		price decimal.Decimal,
		currency string,
	) (uuid.UUID, error)
	Get(ctx context.Context, ID uuid.UUID) (Payment, error)
	GetForOrder(ctx context.Context, orderID uuid.UUID) ([]Payment, error)
}

type paymentService struct {
	repository payment.PaymentRepository
}

func NewService(repository payment.PaymentRepository) PaymentService {
	return &paymentService{
		repository: repository,
	}
}

func (s *paymentService) Create(
	ctx context.Context,
	orderID uuid.UUID,
	paymentMethodID uuid.UUID,
	externalPaymentID *string,
	price decimal.Decimal,
	currency string,
) (uuid.UUID, error) {
	if !price.IsPositive() {
		return uuid.Nil(), errors.ErrInvalidPrice
	}

	return s.repository.Create(ctx, orderID, paymentMethodID, externalPaymentID, price, currency)
}

func (s *paymentService) Get(ctx context.Context, ID uuid.UUID) (Payment, error) {
	dbModel, err := s.repository.Get(ctx, ID)
	if err != nil {
		return Payment{}, err
	}

	return toPayment(dbModel), nil
}

func (s *paymentService) GetForOrder(ctx context.Context, orderID uuid.UUID) ([]Payment, error) {
	dbModels, err := s.repository.GetForOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}

	domains := make([]Payment, len(dbModels))
	for i, m := range dbModels {
		domains[i] = toPayment(m)
	}

	return domains, nil
}

func toPayment(m payment.Payment) Payment {
	return Payment{
		ID:                m.ID,
		OrderID:           m.OrderID,
		PaymentMethodID:   m.PaymentMethodID,
		ExternalPaymentID: m.ExternalPaymentID,
		Price:             m.Price,
		Currency:          m.Currency,
		Status:            PaymentStatus(m.Status),
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
		PaidAt:            m.PaidAt,
	}
}
