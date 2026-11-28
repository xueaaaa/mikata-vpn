package payment_method

import (
	"context"
	"uuid"

	"github.com/xueaaaa/mikata-vpn/internal/repository/payment_method"
)

type PaymentMethodService interface {
	Create(ctx context.Context, providerID uuid.UUID, code string, name string, isActive bool) (uuid.UUID, error)
	Get(ctx context.Context, ID uuid.UUID) (PaymentMethod, error)
	ChangeName(ctx context.Context, ID uuid.UUID, newName string) error
	ChangeActive(ctx context.Context, ID uuid.UUID, isActive bool) error
	Delete(ctx context.Context, ID uuid.UUID) error
}

type paymentMethodService struct {
	repository payment_method.PaymentMethodRepository
}

func NewService(repository payment_method.PaymentMethodRepository) PaymentMethodService {
	return &paymentMethodService{
		repository: repository,
	}
}

func (s *paymentMethodService) Create(ctx context.Context, providerID uuid.UUID, code string, name string, isActive bool) (uuid.UUID, error) {
	return s.repository.Create(ctx, providerID, code, name, isActive)
}

func (s *paymentMethodService) Get(ctx context.Context, ID uuid.UUID) (PaymentMethod, error) {
	dbModel, err := s.repository.Get(ctx, ID)
	if err != nil {
		return PaymentMethod{}, err
	}

	return PaymentMethod{
		ID:         dbModel.ID,
		ProviderID: dbModel.ProviderID,
		Code:       dbModel.Code,
		Name:       dbModel.Name,
		IsActive:   dbModel.IsActive,
		CreatedAt:  dbModel.CreatedAt,
		UpdatedAt:  dbModel.UpdatedAt,
	}, nil
}

func (s *paymentMethodService) ChangeName(ctx context.Context, ID uuid.UUID, newName string) error {
	return s.repository.ChangeName(ctx, ID, newName)
}

func (s *paymentMethodService) ChangeActive(ctx context.Context, ID uuid.UUID, isActive bool) error {
	return s.repository.ChangeActive(ctx, ID, isActive)
}

func (s *paymentMethodService) Delete(ctx context.Context, ID uuid.UUID) error {
	return s.repository.Delete(ctx, ID)
}
