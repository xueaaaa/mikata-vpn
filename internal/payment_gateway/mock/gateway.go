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
	g.interceptAuthorization(req)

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
	defer request.Body.Close()

	paymentID := request.Header.Get("X-Mock-Payment-Id")
	if paymentID == "" {
		return nil, errors.ErrVerifyingWebhook
	}

	signature := request.Header.Get("X-Mock-Signature")
	if signature == "" {
		return nil, errors.ErrVerifyingWebhook
	}

	data, err := io.ReadAll(request.Body)
	if err != nil {
		return nil, errors.ErrVerifyingWebhook
	}

	webhookPayment := struct {
		PaymentID string `json:"payment_id"`
		Status    string `json:"status"`
		Amount    string `json:"amount"`
		Currency  string `json:"currency"`
	}{}
	err = json.Unmarshal(data, &webhookPayment)
	if err != nil {
		return nil, errors.ErrVerifyingWebhook
	}

	req, err := http.NewRequest(http.MethodGet, g.baseURL+"/verify/"+webhookPayment.PaymentID, nil)
	if err != nil {
		return nil, errors.ErrVerifyingWebhook
	}
	g.interceptAuthorization(req)

	verifyReq, err := g.client.Do(req)
	if err != nil {
		return nil, errors.ErrVerifyingWebhook
	}
	defer verifyReq.Body.Close()

	data, err = io.ReadAll(verifyReq.Body)
	if err != nil {
		return nil, errors.ErrVerifyingWebhook
	}

	verifyPayment := struct {
		ID        string `json:"id"`
		Amount    string `json:"amount"`
		Currency  string `json:"currency"`
		OrderID   string `json:"order_id"`
		Status    string `json:"status"`
		CreatedAt string `json:"created"`
	}{}

	err = json.Unmarshal(data, &verifyPayment)
	if err != nil {
		return nil, errors.ErrVerifyingWebhook
	}

	if webhookPayment.PaymentID != verifyPayment.ID ||
		webhookPayment.Amount != verifyPayment.Amount ||
		webhookPayment.Currency != verifyPayment.Currency ||
		webhookPayment.Status != verifyPayment.Status ||
		paymentID != verifyPayment.ID {
		return nil, errors.ErrVerifyingWebhook
	}

	return &payment_gateway.WebhookEvent{
		ExternalID: verifyPayment.ID,
		Status:     g.MapStatus(verifyPayment.Status),
	}, nil
}

func (g *MockGateway) MapStatus(gatewayStatus any) payment_gateway.PaymentStatus {
	str := gatewayStatus.(string)

	switch str {
	case "succeeded":
		return payment_gateway.PaymentPaid
	case "failed":
		return payment_gateway.PaymentFailed
	case "cancelled":
		return payment_gateway.PaymentCancelled
	default:
		return payment_gateway.PaymentUnknown
	}
}

func (g *MockGateway) interceptAuthorization(request *http.Request) {
	request.Header.Add("Authorization", "Bearer sk_test_L9ptgAO6u92DgnlmdDxd8435TKeWeyIY")
}
