package payment

import (
	"context"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/payment_gateway"
	"github.com/xueaaaa/mikata-vpn/internal/repository/payment"
)

type PaymentService interface {
	Create(ctx context.Context, orderID uuid.UUID, userID uuid.UUID) (uuid.UUID, string, error)
	Get(ctx context.Context, ID uuid.UUID) (Payment, error)
	GetForOrder(ctx context.Context, orderID uuid.UUID) ([]Payment, error)
	ChangeExternalPaymentID(ctx context.Context, ID uuid.UUID, newExternalPaymentID string, newPaymentURL string) error
	ApplyWebhook(ctx context.Context, externalPaymentID string, status PaymentStatus) error
}

type paymentService struct {
	repository payment.PaymentRepository
	pgRegistry *payment_gateway.PaymentGatewayRegistry
}

func NewService(
	repository payment.PaymentRepository,
	pgRegistry *payment_gateway.PaymentGatewayRegistry,
) PaymentService {
	return &paymentService{
		repository: repository,
		pgRegistry: pgRegistry,
	}
}

func (s *paymentService) Create(
	ctx context.Context,
	orderID uuid.UUID,
	userID uuid.UUID,
) (uuid.UUID, string, error) {
	paymentId, err := s.repository.Create(ctx, orderID, userID)
	if err != nil {
		return uuid.Nil(), "", err
	}

	p, err := s.Get(ctx, paymentId)
	if err != nil {
		return uuid.Nil(), "", err
	}

	if p.PaymentURL != nil && *p.PaymentURL != "" {
		return paymentId, *p.PaymentURL, nil
	}

	gateway, ok := s.pgRegistry.Get(p.PaymentProviderCode)
	if !ok {
		return uuid.Nil(), "", errors.ErrPaymentProviderNotFound
	}

	currency := &p.Currency
	req := payment_gateway.PaymentRequest{
		ID:       paymentId,
		UserID:   userID,
		Amount:   p.Price,
		Currency: currency,
	}

	resp, err := gateway.CreatePayment(ctx, req)
	if err != nil {
		return uuid.Nil(), "", err
	}

	err = s.ChangeExternalPaymentID(ctx, paymentId, resp.ExternalID, resp.PaymentURL)
	if err != nil {
		return uuid.Nil(), "", err
	}

	return paymentId, resp.PaymentURL, nil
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

func (s *paymentService) ChangeExternalPaymentID(
	ctx context.Context,
	ID uuid.UUID,
	newExternalPaymentID string,
	newPaymentURL string,
) error {
	return s.repository.ChangeExternalPaymentID(ctx, ID, newExternalPaymentID, newPaymentURL)
}

func (s *paymentService) ApplyWebhook(ctx context.Context, externalPaymentID string, status PaymentStatus) error {
	return s.repository.ChangeStatus(ctx, externalPaymentID, int(status))
}

func toPayment(m payment.Payment) Payment {
	return Payment{
		ID:                  m.ID,
		OrderID:             m.OrderID,
		PaymentProviderCode: m.PaymentProviderCode,
		ExternalPaymentID:   m.ExternalPaymentID,
		PaymentURL:          m.PaymentURL,
		Price:               m.Price,
		Currency:            m.Currency,
		Status:              PaymentStatus(m.Status),
		CreatedAt:           m.CreatedAt,
		UpdatedAt:           m.UpdatedAt,
		PaidAt:              m.PaidAt,
	}
}
