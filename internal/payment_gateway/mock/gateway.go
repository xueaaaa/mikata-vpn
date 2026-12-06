package mock

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/shopspring/decimal"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/payment_gateway"
)

type MockGateway struct {
	client  *http.Client
	logger  *slog.Logger
	baseURL string
}

func (g *MockGateway) Init(logger *slog.Logger, baseURL string, timeout time.Duration) {
	g.logger = logger
	g.baseURL = baseURL
	g.client = &http.Client{Timeout: timeout}
}

func (g *MockGateway) CreatePayment(ctx context.Context, request payment_gateway.PaymentRequest) (payment_gateway.PaymentResponse, error) {
	formattedRequest := struct {
		Amount   decimal.Decimal `json:"amount"`
		Currency *string         `json:"currency"`
		OrderID  string          `json:"order_id"`
	}{request.Amount, request.Currency, request.ID.String()}
	jsn, err := json.Marshal(formattedRequest)
	if err != nil {
		return payment_gateway.PaymentResponse{}, err
	}

	req, err := http.NewRequest(http.MethodPost, g.baseURL+"/init", bytes.NewBuffer(jsn))
	if err != nil {
		return payment_gateway.PaymentResponse{}, err
	}
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("Authorization", "Bearer sk_test_L9ptgAO6u92DgnlmdDxd8435TKeWeyIY")

	resp, err := g.client.Do(req)
	if err != nil {
		return payment_gateway.PaymentResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		g.logger.Error("mock gateway: unexpected status code", "status", resp.StatusCode)
		return payment_gateway.PaymentResponse{}, errors.ErrPaymentGatewayCreate
	}

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return payment_gateway.PaymentResponse{}, err
	}

	gatewayResp := struct {
		ID         string `json:"id"`
		PaymentURL string `json:"payment_url"`
	}{}
	err = json.Unmarshal(respBytes, &gatewayResp)
	if err != nil {
		return payment_gateway.PaymentResponse{}, err
	}

	return payment_gateway.PaymentResponse{
		ExternalID: gatewayResp.ID,
		PaymentURL: gatewayResp.PaymentURL,
	}, nil
}

func (g *MockGateway) VerifyWebhook(request *http.Request) (*payment_gateway.WebhookEvent, error) {
	panic("not yet implemented")
}
