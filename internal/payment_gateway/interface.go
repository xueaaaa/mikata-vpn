package payment_gateway

import (
	"context"
	"net/http"
)

type PaymentGateway interface {
	CreatePayment(ctx context.Context, request PaymentRequest) (PaymentResponse, error)
	VerifyWebhook(request *http.Request) (*WebhookEvent, error)
}
