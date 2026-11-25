package payment_provider

import (
	"context"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/repository/payment_provider"
)

type PaymentProviderService interface {
	Create(ctx context.Context, code string, name string, isActive bool) (uuid.UUID, error)
	Get(ctx context.Context, code string) (PaymentProvider, error)
	ChangeName(ctx context.Context, code string, newName string) error
	ChangeActive(ctx context.Context, code string, isActive bool) error
	Delete(ctx context.Context, code string) error
}

type paymentProviderService struct {
	repository payment_provider.PaymentProviderRepository
}

func NewPaymentProviderService(repository payment_provider.PaymentProviderRepository) PaymentProviderService {
	return &paymentProviderService{
		repository: repository,
	}
}

func (p paymentProviderService) Create(ctx context.Context, code string, name string, isActive bool) (uuid.UUID, error) {
	return p.repository.Create(ctx, code, name, isActive)
}

func (p paymentProviderService) Get(ctx context.Context, code string) (PaymentProvider, error) {
	dbModel, err := p.Get(ctx, code)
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

func (p paymentProviderService) ChangeName(ctx context.Context, code string, newName string) error {
	return p.repository.ChangeName(ctx, code, newName)
}

func (p paymentProviderService) ChangeActive(ctx context.Context, code string, isActive bool) error {
	return p.repository.ChangeActive(ctx, code, isActive)
}

func (p paymentProviderService) Delete(ctx context.Context, code string) error {
	return p.repository.Delete(ctx, code)
}
