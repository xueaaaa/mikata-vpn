package api_client

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
	"uuid"

	"github.com/mymmrac/telego"
	"github.com/xueaaaa/mikata-vpn/internal/config"
	errors2 "github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/service/payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/service/plan"
	"github.com/xueaaaa/mikata-vpn/internal/service/plan_payment_provider"
)

type APIClient struct {
	httpClient *http.Client
	baseURL    string
}

func NewAPIClient(timeout time.Duration, cfg config.Config) *APIClient {
	return &APIClient{
		httpClient: &http.Client{Timeout: timeout},
		baseURL:    "http://backend:8080",
	}
}

func (c *APIClient) CreateUser(user telego.User) error {
	body := struct {
		TelegramID int64  `json:"telegram_id"`
		Username   string `json:"username"`
	}{user.ID, user.Username}
	bodyJson, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/api/user", bytes.NewBuffer(bodyJson))
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusConflict {
		return c.handleError(resp)
	}

	return nil
}

func (c *APIClient) GetPlan(telegramID int64, planID uuid.UUID) (plan.Plan, error) {
	body := struct {
		ID uuid.UUID `json:"id"`
	}{planID}
	bodyJson, err := json.Marshal(body)
	if err != nil {
		return plan.Plan{}, err
	}

	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/plan", bytes.NewBuffer(bodyJson))
	if err != nil {
		return plan.Plan{}, err
	}
	c.interceptUserTelegramID(req, telegramID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return plan.Plan{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return plan.Plan{}, c.handleError(resp)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return plan.Plan{}, err
	}

	var got plan.Plan
	if err = json.Unmarshal(data, &got); err != nil {
		return plan.Plan{}, err
	}

	return got, nil
}

func (c *APIClient) GetPlans(telegramID int64) ([]plan.Plan, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/plan/all", nil)
	if err != nil {
		return nil, err
	}
	c.interceptUserTelegramID(req, telegramID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.handleError(resp)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var plans []plan.Plan
	err = json.Unmarshal(data, &plans)
	if err != nil {
		return nil, err
	}

	return plans, nil
}

func (c *APIClient) GetPaymentProvider(telegramID int64, paymentProviderID uuid.UUID) (payment_provider.PaymentProvider, error) {
	body := struct {
		ID uuid.UUID `json:"id"`
	}{paymentProviderID}
	bodyJson, err := json.Marshal(body)

	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/payment-provider", bytes.NewBuffer(bodyJson))
	if err != nil {
		return payment_provider.PaymentProvider{}, err
	}
	c.interceptUserTelegramID(req, telegramID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return payment_provider.PaymentProvider{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return payment_provider.PaymentProvider{}, c.handleError(resp)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return payment_provider.PaymentProvider{}, err
	}

	var pp payment_provider.PaymentProvider
	err = json.Unmarshal(data, &pp)
	if err != nil {
		return payment_provider.PaymentProvider{}, err
	}

	return pp, nil
}

func (c *APIClient) GetPlanPaymentProviders(
	telegramID int64,
	planID uuid.UUID,
) ([]plan_payment_provider.PlanPaymentProvider, error) {
	body := struct {
		PlanID uuid.UUID `json:"plan_id"`
	}{planID}
	bodyJson, err := json.Marshal(body)

	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/plan-payment-provider/plan", bytes.NewBuffer(bodyJson))
	if err != nil {
		return nil, err
	}
	c.interceptUserTelegramID(req, telegramID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.handleError(resp)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var ppps []plan_payment_provider.PlanPaymentProvider
	err = json.Unmarshal(data, &ppps)
	if err != nil {
		return nil, err
	}

	return ppps, nil
}

func (c *APIClient) interceptUserTelegramID(req *http.Request, telegramID int64) {
	req.Header.Set("X-Telegram-ID", strconv.FormatInt(telegramID, 10))
}

func (c *APIClient) handleError(resp *http.Response) error {
	status := fmt.Sprintf("bot %s %s: HTTP %d", resp.Request.Method, resp.Request.URL.Path, resp.StatusCode)

	var apiErr errors2.ErrorResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiErr); err != nil {
		return fmt.Errorf("%s: decode error response: %w", status, err)
	}

	if apiErr.Message != "" {
		status += ": " + apiErr.Message
	}
	return errors.New(status)
}
