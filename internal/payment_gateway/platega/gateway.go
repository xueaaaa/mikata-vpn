package platega

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"
	"uuid"

	"github.com/shopspring/decimal"
	"github.com/xueaaaa/mikata-vpn/internal/config"
	"github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/payment_gateway"
)

type PlategaGateway struct {
	cfg     config.Config
	client  *http.Client
	logger  *slog.Logger
	baseURL string
}

func NewGateway(cfg config.Config) *PlategaGateway {
	return &PlategaGateway{
		cfg: cfg,
	}
}

func (g *PlategaGateway) Init(logger *slog.Logger, baseURL string, timeout time.Duration) {
	g.logger = logger
	g.baseURL = baseURL
	g.client = &http.Client{Timeout: timeout}
}

func (g *PlategaGateway) CreatePayment(
	ctx context.Context,
	request payment_gateway.PaymentRequest,
) (payment_gateway.PaymentResponse, error) {
	reqBody := struct {
		PaymentDetails struct {
			Amount   json.Number `json:"amount"`
			Currency string      `json:"currency"`
		} `json:"paymentDetails"`
		Description string `json:"description"`
		ReturnURL   string `json:"return"`
		FailedURL   string `json:"failedUrl"`
		Metadata    struct {
			UserID    string `json:"userId"`
			UserEmail string `json:"user_email"`
		} `json:"metadata"`
	}{
		PaymentDetails: struct {
			Amount   json.Number `json:"amount"`
			Currency string      `json:"currency"`
		}{Amount: json.Number(request.Amount.String()), Currency: *request.Currency},
		Description: request.ID.String(),
		ReturnURL:   "https://t.me/" + g.cfg.TelegramBot.Username,
		FailedURL:   "https://t.me/" + g.cfg.TelegramBot.Username,
		Metadata: struct {
			UserID    string `json:"userId"`
			UserEmail string `json:"user_email"`
		}{UserID: request.UserID.String(), UserEmail: request.UserID.String() + "@gmail.com"},
	}
	jsn, err := json.Marshal(reqBody)
	if err != nil {
		return payment_gateway.PaymentResponse{}, err
	}

	req, err := http.NewRequest(http.MethodPost, g.baseURL+"/v2/transaction/process", bytes.NewBuffer(jsn))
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
		g.logger.Error("platega gateway: unexpected status code", "status", resp.StatusCode)
		return payment_gateway.PaymentResponse{}, errors.ErrPaymentGatewayCreate
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return payment_gateway.PaymentResponse{}, err
	}

	gatewayResp := struct {
		TransactionID string `json:"transactionId"`
		URL           string `json:"url"`
		Redirect      string `json:"redirect"`
	}{}
	err = json.Unmarshal(data, &gatewayResp)
	if err != nil {
		return payment_gateway.PaymentResponse{}, err
	}

	if gatewayResp.URL == "" && gatewayResp.Redirect != "" {
		gatewayResp.URL = gatewayResp.Redirect
	}
	
	if gatewayResp.URL == "" || gatewayResp.TransactionID == "" {
		return payment_gateway.PaymentResponse{}, errors.ErrPaymentGatewayCreate
	}

	return payment_gateway.PaymentResponse{
		ExternalID: gatewayResp.TransactionID,
		PaymentURL: gatewayResp.URL,
	}, nil
}

func (g *PlategaGateway) VerifyWebhook(request *http.Request) (*payment_gateway.WebhookEvent, error) {
	defer request.Body.Close()

	merchantID := request.Header.Get("X-MerchantId")
	secret := request.Header.Get("X-Secret")

	if merchantID == "" || secret == "" ||
		merchantID != g.cfg.Platega.MerchantID ||
		subtle.ConstantTimeCompare(
			[]byte(secret),
			[]byte(g.cfg.Platega.Secret),
		) != 1 {
		return nil, errors.ErrVerifyingWebhook
	}

	data, err := io.ReadAll(request.Body)
	if err != nil {
		return nil, errors.ErrVerifyingWebhook
	}

	webhookPayment := struct {
		PaymentID uuid.UUID       `json:"id"`
		Amount    decimal.Decimal `json:"amount"`
		Currency  string          `json:"currency"`
		Status    string          `json:"status"`
	}{}
	err = json.Unmarshal(data, &webhookPayment)
	if err != nil {
		return nil, errors.ErrVerifyingWebhook
	}

	req, err := http.NewRequest(http.MethodGet, g.baseURL+"/transaction/"+webhookPayment.PaymentID.String(), nil)
	if err != nil {
		return nil, errors.ErrVerifyingWebhook
	}
	req.Header.Add("Content-Type", "application/json")
	g.interceptAuthorization(req)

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

	verifyPayment := struct {
		PaymentID      string `json:"id"`
		PaymentDetails struct {
			Amount   decimal.Decimal `json:"amount"`
			Currency string          `json:"currency"`
		} `json:"paymentDetails"`
		Status string `json:"status"`
	}{}

	err = json.Unmarshal(data, &verifyPayment)
	if err != nil {
		return nil, errors.ErrVerifyingWebhook
	}

	if webhookPayment.PaymentID.String() != verifyPayment.PaymentID ||
		!webhookPayment.Amount.Equal(verifyPayment.PaymentDetails.Amount) ||
		webhookPayment.Currency != verifyPayment.PaymentDetails.Currency ||
		webhookPayment.Status != verifyPayment.Status {
		return nil, errors.ErrVerifyingWebhook
	}

	return &payment_gateway.WebhookEvent{
		ExternalID: verifyPayment.PaymentID,
		Status:     g.MapStatus(verifyPayment.Status),
	}, nil
}

func (g *PlategaGateway) MapStatus(gatewayStatus any) payment_gateway.PaymentStatus {
	str := gatewayStatus.(string)

	switch str {
	case "PENDING":
		return payment_gateway.PaymentPending
	case "CANCELED":
		return payment_gateway.PaymentCancelled
	case "CONFIRMED":
		return payment_gateway.PaymentPaid
	case "CHARGEBACKED":
		return payment_gateway.PaymentRefunded
	default:
		return payment_gateway.PaymentUnknown
	}
}

func (g *PlategaGateway) interceptAuthorization(req *http.Request) {
	req.Header.Add("X-MerchantId", g.cfg.Platega.MerchantID)
	req.Header.Add("X-Secret", g.cfg.Platega.Secret)
}
