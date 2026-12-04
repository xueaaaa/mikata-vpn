package payment_gateway

type PaymentGatewayRegistry struct {
	gateways map[string]PaymentGateway
}

func (r *PaymentGatewayRegistry) Register(code string, gateway PaymentGateway) {
	r.gateways[code] = gateway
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
