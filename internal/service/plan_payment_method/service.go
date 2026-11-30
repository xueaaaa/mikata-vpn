package plan_payment_method

import (
	"context"
	"uuid"

	"github.com/shopspring/decimal"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/repository/plan_payment_method"
)

type PlanPaymentMethodService interface {
	Create(
		ctx context.Context,
		planID uuid.UUID,
		paymentMethodID uuid.UUID,
		price decimal.Decimal,
		currency string,
		isActive bool,
	) (uuid.UUID, error)
	Get(ctx context.Context, ID uuid.UUID) (PlanPaymentMethod, error)
	GetForPlan(ctx context.Context, planID uuid.UUID) ([]PlanPaymentMethod, error)
	ChangePrice(ctx context.Context, ID uuid.UUID, newPrice decimal.Decimal) error
	ChangeCurrency(ctx context.Context, ID uuid.UUID, newCurrency string) error
	ChangeActive(ctx context.Context, ID uuid.UUID, isActive bool) error
	Delete(ctx context.Context, ID uuid.UUID) error
}

type planPaymentMethodService struct {
	repository plan_payment_method.PlanPaymentMethodRepository
}

func NewService(repository plan_payment_method.PlanPaymentMethodRepository) PlanPaymentMethodService {
	return &planPaymentMethodService{
		repository: repository,
	}
}

func (s *planPaymentMethodService) Create(
	ctx context.Context,
	planID uuid.UUID,
	paymentMethodID uuid.UUID,
	price decimal.Decimal,
	currency string,
	isActive bool,
) (uuid.UUID, error) {
	if !price.IsPositive() {
		return uuid.Nil(), errors.ErrInvalidPrice
	}

	return s.repository.Create(ctx, planID, paymentMethodID, price, currency, isActive)
}

func (s *planPaymentMethodService) Get(ctx context.Context, ID uuid.UUID) (PlanPaymentMethod, error) {
	dbModel, err := s.repository.Get(ctx, ID)
	if err != nil {
		return PlanPaymentMethod{}, err
	}

	return PlanPaymentMethod{
		ID:              dbModel.ID,
		PlanID:          dbModel.PlanID,
		PaymentMethodID: dbModel.PaymentMethodID,
		Price:           dbModel.Price,
		Currency:        dbModel.Currency,
		IsActive:        dbModel.IsActive,
		CreatedAt:       dbModel.CreatedAt,
		UpdatedAt:       dbModel.UpdatedAt,
	}, nil
}

func (s *planPaymentMethodService) GetForPlan(ctx context.Context, planID uuid.UUID) ([]PlanPaymentMethod, error) {
	dbModels, err := s.repository.GetForPlan(ctx, planID)
	if err != nil {
		return nil, err
	}

	domains := make([]PlanPaymentMethod, len(dbModels))
	for i, m := range dbModels {
		domains[i] = PlanPaymentMethod{
			ID:              m.ID,
			PlanID:          m.PlanID,
			PaymentMethodID: m.PaymentMethodID,
			Price:           m.Price,
			Currency:        m.Currency,
			IsActive:        m.IsActive,
			CreatedAt:       m.CreatedAt,
			UpdatedAt:       m.UpdatedAt,
		}
	}

	return domains, nil
}

func (s *planPaymentMethodService) ChangePrice(ctx context.Context, ID uuid.UUID, newPrice decimal.Decimal) error {
	if !newPrice.IsPositive() {
		return errors.ErrInvalidPrice
	}

	return s.repository.ChangePrice(ctx, ID, newPrice)
}

func (s *planPaymentMethodService) ChangeCurrency(ctx context.Context, ID uuid.UUID, newCurrency string) error {
	return s.repository.ChangeCurrency(ctx, ID, newCurrency)
}

func (s *planPaymentMethodService) ChangeActive(ctx context.Context, ID uuid.UUID, isActive bool) error {
	return s.repository.ChangeActive(ctx, ID, isActive)
}

func (s *planPaymentMethodService) Delete(ctx context.Context, ID uuid.UUID) error {
	return s.repository.Delete(ctx, ID)
}
