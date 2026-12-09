package payment_gateway

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

type PaymentGateway interface {
	Init(logger *slog.Logger, baseURL string, timeout time.Duration)
	CreatePayment(ctx context.Context, request PaymentRequest) (PaymentResponse, error)
	VerifyWebhook(request *http.Request) (*WebhookEvent, error)
	MapStatus(gatewayStatus any) PaymentStatus
}
