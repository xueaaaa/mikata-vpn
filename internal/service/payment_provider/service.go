package payment_provider

import (
	"context"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/repository/payment_provider"
)

type PaymentProviderService interface {
	Create(ctx context.Context, code string, name string, isActive bool) (uuid.UUID, error)
	Get(ctx context.Context, code string) (PaymentProvider, error)
	GetByID(ctx context.Context, ID uuid.UUID) (PaymentProvider, error)
	ChangeName(ctx context.Context, code string, newName string) error
	ChangeActive(ctx context.Context, code string, isActive bool) error
	Delete(ctx context.Context, code string) error
}

type paymentProviderService struct {
	repository payment_provider.PaymentProviderRepository
}

func NewService(repository payment_provider.PaymentProviderRepository) PaymentProviderService {
	return &paymentProviderService{
		repository: repository,
	}
}

func (s *paymentProviderService) Create(ctx context.Context, code string, name string, isActive bool) (uuid.UUID, error) {
	return s.repository.Create(ctx, code, name, isActive)
}

func (s *paymentProviderService) Get(ctx context.Context, code string) (PaymentProvider, error) {
	return toPaymentProvider(s.repository.Get(ctx, code))
}

func (s *paymentProviderService) GetByID(ctx context.Context, ID uuid.UUID) (PaymentProvider, error) {
	return toPaymentProvider(s.repository.GetByID(ctx, ID))
}

func toPaymentProvider(dbModel payment_provider.PaymentProvider, err error) (PaymentProvider, error) {
	if err != nil {
		return PaymentProvider{}, err
	}

	return PaymentProvider{
		ID:        dbModel.ID,
		Code:      dbModel.Code,
		Name:      dbModel.Name,
		IsActive:  dbModel.IsActive,
		CreatedAt: dbModel.CreatedAt,
		UpdatedAt: dbModel.UpdatedAt,
	}, nil
}

func (s *paymentProviderService) ChangeName(ctx context.Context, code string, newName string) error {
	return s.repository.ChangeName(ctx, code, newName)
}

func (s *paymentProviderService) ChangeActive(ctx context.Context, code string, isActive bool) error {
	return s.repository.ChangeActive(ctx, code, isActive)
}

func (s *paymentProviderService) Delete(ctx context.Context, code string) error {
	return s.repository.Delete(ctx, code)
}
