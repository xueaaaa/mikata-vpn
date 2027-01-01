package yookassa

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/xueaaaa/mikata-vpn/internal/config"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/payment_gateway"
)

type YookassaGateway struct {
	cfg     config.Config
	client  *http.Client
	logger  *slog.Logger
	baseURL string
}

func NewGateway(cfg config.Config) *YookassaGateway {
	return &YookassaGateway{
		cfg: cfg,
	}
}

func (g *YookassaGateway) Init(logger *slog.Logger, baseURL string, timeout time.Duration) {
	g.logger = logger
	g.baseURL = baseURL
	g.client = &http.Client{Timeout: timeout}
}

func (g *YookassaGateway) CreatePayment(
	ctx context.Context,
	request payment_gateway.PaymentRequest,
) (payment_gateway.PaymentResponse, error) {
	merchantCustomerID := request.UserID.String()
	reqBody := PaymentRequest{
		Amount: Amount{
			Value:    request.Amount,
			Currency: *request.Currency,
		},
		Confirmation: ConfirmationRequest{
			Type:      "redirect",
			ReturnURL: "https://t.me/" + g.cfg.TelegramBot.Username,
		},
		Capture: true,
		AntifraudData: &AntifraudData{
			MerchantCustomerID: merchantCustomerID,
		},
		MerchantCustomerID: &merchantCustomerID,
	}
	reqJson, err := json.Marshal(reqBody)
	if err != nil {
		return payment_gateway.PaymentResponse{}, err
	}

	req, err := http.NewRequest(http.MethodPost, g.baseURL+"/payments", bytes.NewBuffer(reqJson))
	if err != nil {
		return payment_gateway.PaymentResponse{}, err
	}
	if err = g.interceptAuthorization(req); err != nil {
		return payment_gateway.PaymentResponse{}, err
	}
	g.interceptIdempotenceKey(req, request.ID.String())
	req.Header.Add("Content-Type", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return payment_gateway.PaymentResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		g.logger.Error("yookassa gateway: unexpected status code", "status", resp.StatusCode)
		return payment_gateway.PaymentResponse{}, errors.ErrPaymentGatewayCreate
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return payment_gateway.PaymentResponse{}, err
	}

	var p Payment
	err = json.Unmarshal(data, &p)
	if err != nil {
		return payment_gateway.PaymentResponse{}, err
	}

	return payment_gateway.PaymentResponse{
		ExternalID: p.ID,
		PaymentURL: p.Confirmation.ConfirmationURL,
	}, nil
}

func (g *YookassaGateway) VerifyWebhook(request *http.Request) (*payment_gateway.WebhookEvent, error) {
	defer request.Body.Close()

	data, err := io.ReadAll(request.Body)
	if err != nil {
		return nil, errors.ErrVerifyingWebhook
	}

	var webhookBody struct {
		Payment Payment `json:"object"`
	}
	err = json.Unmarshal(data, &webhookBody)
	if err != nil {
		return nil, errors.ErrVerifyingWebhook
	}

	req, err := http.NewRequest(http.MethodGet, g.baseURL+"/payments/"+webhookBody.Payment.ID, nil)
	if err != nil {
		return nil, errors.ErrVerifyingWebhook
	}
	if err = g.interceptAuthorization(req); err != nil {
		return nil, errors.ErrVerifyingWebhook
	}

	verifyReq, err := g.client.Do(req)
	if err != nil {
		return nil, errors.ErrVerifyingWebhook
	}
	defer verifyReq.Body.Close()

	if verifyReq.StatusCode != http.StatusOK {
		return nil, errors.ErrVerifyingWebhook
	}

	data, err = io.ReadAll(verifyReq.Body)
	if err != nil {
		return nil, errors.ErrVerifyingWebhook
	}

	var verifyPayment Payment
	err = json.Unmarshal(data, &verifyPayment)
	if err != nil {
		return nil, errors.ErrVerifyingWebhook
	}

	if webhookBody.Payment.ID != verifyPayment.ID ||
		!webhookBody.Payment.Amount.Value.Equal(verifyPayment.Amount.Value) ||
		webhookBody.Payment.Amount.Currency != verifyPayment.Amount.Currency ||
		webhookBody.Payment.Status != verifyPayment.Status {
		return nil, errors.ErrVerifyingWebhook
	}

	return &payment_gateway.WebhookEvent{
		ExternalID: verifyPayment.ID,
		Status:     g.MapStatus(verifyPayment.Status),
	}, nil
}

func (g *YookassaGateway) MapStatus(gatewayStatus any) payment_gateway.PaymentStatus {
	str := gatewayStatus.(string)

	switch str {
	case "pending":
		return payment_gateway.PaymentPending
	case "waiting_for_capture":
		return payment_gateway.PaymentPending
	case "succeeded":
		return payment_gateway.PaymentPaid
	case "canceled":
		return payment_gateway.PaymentCancelled
	default:
		return payment_gateway.PaymentUnknown
	}

}

func (g *YookassaGateway) interceptAuthorization(req *http.Request) error {
	if g.cfg.Yookassa.ShopID == "" {
		g.logger.Error("yookassa: intercepting authorization: missing shop ID")
		return errors.ErrYookassaAuthorization
	}
	if g.cfg.Yookassa.SecretKey == "" {
		g.logger.Error("yookassa: intercepting authorization: missing secret key")
		return errors.ErrYookassaAuthorization
	}

	req.SetBasicAuth(g.cfg.Yookassa.ShopID, g.cfg.Yookassa.SecretKey)
	return nil
}

func (g *YookassaGateway) interceptIdempotenceKey(req *http.Request, key string) {
	req.Header.Set("Idempotence-Key", key)
}
