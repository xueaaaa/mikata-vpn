package plan_payment_provider

import (
	"context"
	"uuid"

	"github.com/shopspring/decimal"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/repository/plan_payment_provider"
)

type PlanPaymentProviderService interface {
	Create(
		ctx context.Context,
		planID uuid.UUID,
		paymentProviderID uuid.UUID,
		price decimal.Decimal,
		currency string,
		isActive bool,
	) (uuid.UUID, error)
	Get(ctx context.Context, ID uuid.UUID) (PlanPaymentProvider, error)
	GetForPlan(ctx context.Context, planID uuid.UUID) ([]PlanPaymentProvider, error)
	ChangePrice(ctx context.Context, ID uuid.UUID, newPrice decimal.Decimal) error
	ChangeCurrency(ctx context.Context, ID uuid.UUID, newCurrency string) error
	ChangeActive(ctx context.Context, ID uuid.UUID, isActive bool) error
	Delete(ctx context.Context, ID uuid.UUID) error
}

type planPaymentProviderService struct {
	repository plan_payment_provider.PlanPaymentProviderRepository
}

func NewService(repository plan_payment_provider.PlanPaymentProviderRepository) PlanPaymentProviderService {
	return &planPaymentProviderService{
		repository: repository,
	}
}

func (s *planPaymentProviderService) Create(
	ctx context.Context,
	planID uuid.UUID,
	paymentProviderID uuid.UUID,
	price decimal.Decimal,
	currency string,
	isActive bool,
) (uuid.UUID, error) {
	if !price.IsPositive() {
		return uuid.Nil(), errors.ErrInvalidPrice
	}

	return s.repository.Create(ctx, planID, paymentProviderID, price, currency, isActive)
}

func (s *planPaymentProviderService) Get(ctx context.Context, ID uuid.UUID) (PlanPaymentProvider, error) {
	dbModel, err := s.repository.Get(ctx, ID)
	if err != nil {
		return PlanPaymentProvider{}, err
	}

	return PlanPaymentProvider{
		ID:                dbModel.ID,
		PlanID:            dbModel.PlanID,
		PaymentProviderID: dbModel.PaymentProviderID,
		Price:             dbModel.Price,
		Currency:          dbModel.Currency,
		IsActive:          dbModel.IsActive,
		CreatedAt:         dbModel.CreatedAt,
		UpdatedAt:         dbModel.UpdatedAt,
	}, nil
}

func (s *planPaymentProviderService) GetForPlan(ctx context.Context, planID uuid.UUID) ([]PlanPaymentProvider, error) {
	dbModels, err := s.repository.GetForPlan(ctx, planID)
	if err != nil {
		return nil, err
	}

	domains := make([]PlanPaymentProvider, len(dbModels))
	for i, m := range dbModels {
		domains[i] = PlanPaymentProvider{
			ID:                m.ID,
			PlanID:            m.PlanID,
			PaymentProviderID: m.PaymentProviderID,
			Price:             m.Price,
			Currency:          m.Currency,
			IsActive:          m.IsActive,
			CreatedAt:         m.CreatedAt,
			UpdatedAt:         m.UpdatedAt,
		}
	}

	return domains, nil
}

func (s *planPaymentProviderService) ChangePrice(ctx context.Context, ID uuid.UUID, newPrice decimal.Decimal) error {
	if !newPrice.IsPositive() {
		return errors.ErrInvalidPrice
	}

	return s.repository.ChangePrice(ctx, ID, newPrice)
}

func (s *planPaymentProviderService) ChangeCurrency(ctx context.Context, ID uuid.UUID, newCurrency string) error {
	return s.repository.ChangeCurrency(ctx, ID, newCurrency)
}

func (s *planPaymentProviderService) ChangeActive(ctx context.Context, ID uuid.UUID, isActive bool) error {
	return s.repository.ChangeActive(ctx, ID, isActive)
}

func (s *planPaymentProviderService) Delete(ctx context.Context, ID uuid.UUID) error {
	return s.repository.Delete(ctx, ID)
}
