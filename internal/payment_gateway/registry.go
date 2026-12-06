package payment_gateway

import (
	"context"
	"errors"
	"uuid"

	apperrors "github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/service/payment_provider"
)

type PaymentGatewayRegistry struct {
	gateways        map[string]PaymentGateway
	providerService payment_provider.PaymentProviderService
}

func NewRegistry(providerService payment_provider.PaymentProviderService) *PaymentGatewayRegistry {
	return &PaymentGatewayRegistry{
		gateways:        make(map[string]PaymentGateway),
		providerService: providerService,
	}
}

func (r *PaymentGatewayRegistry) Register(
	code string,
	name string,
	isActive bool,
	gateway PaymentGateway) (uuid.UUID, error) {
	ctx := context.Background()
	id, err := r.providerService.Create(ctx, code, name, isActive)
	if errors.Is(err, apperrors.ErrPaymentProviderAlreadyExists) {
		provider, getErr := r.providerService.Get(ctx, code)
		if getErr != nil {
			return uuid.Nil(), getErr
		}
		id = provider.ID
	} else if err != nil {
		return uuid.Nil(), err
	}

	r.gateways[code] = gateway
	return id, nil
}

func (r *PaymentGatewayRegistry) Get(code string) PaymentGateway {
	if gateway, ok := r.gateways[code]; ok {
		return gateway
	}
	return nil
}

func (r *PaymentGatewayRegistry) Exists(code string) bool {
	_, ok := r.gateways[code]
	return ok
}
