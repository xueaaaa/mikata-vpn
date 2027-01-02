package api_client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
	"uuid"

	"github.com/shopspring/decimal"
	"github.com/xueaaaa/mikata-vpn/internal/service/notification"
	"github.com/xueaaaa/mikata-vpn/internal/service/payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/service/plan"
	"github.com/xueaaaa/mikata-vpn/internal/service/plan_payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/service/user"
)

type APIClient struct {
	httpClient *http.Client
	baseURL    string
}

func NewAPIClient(timeout time.Duration) *APIClient {
	return &APIClient{
		httpClient: &http.Client{Timeout: timeout},
		baseURL:    "http://backend:8080",
	}
}

func (c *APIClient) GetUser(telegramID int64, targetID int64) (user.User, error) {
	body := struct {
		TargetID int64 `json:"telegram_id"`
	}{targetID}
	var got user.User
	err := c.request(telegramID, http.MethodGet, "/api/user/", body, &got)
	return got, err
}

func (c *APIClient) BlockUser(telegramID int64, targetID int64, blocked bool) error {
	body := struct {
		TargetID int64 `json:"telegram_id"`
		Blocked  bool  `json:"blocked"`
	}{targetID, blocked}
	return c.request(telegramID, http.MethodPatch, "/api/user/block", body, nil)
}

func (c *APIClient) ChangeUsername(telegramID int64, targetID int64, username string) error {
	body := struct {
		TargetID int64  `json:"telegram_id"`
		Username string `json:"new_username"`
	}{targetID, username}
	return c.request(telegramID, http.MethodPatch, "/api/user/username", body, nil)
}

func (c *APIClient) DeleteUser(telegramID int64, targetID int64) error {
	body := struct {
		TargetID int64 `json:"telegram_id"`
	}{targetID}
	return c.request(telegramID, http.MethodDelete, "/api/user/", body, nil)
}

func (c *APIClient) GetPlans(telegramID int64) ([]plan.Plan, error) {

	var got []plan.Plan
	err := c.request(telegramID, http.MethodGet, "/api/plan/all", nil, &got)
	return got, err
}

func (c *APIClient) GetAllTrials(telegramID int64) ([]plan.Plan, error) {
	var got []plan.Plan
	err := c.request(telegramID, http.MethodGet, "/api/plan/trial/all", nil, &got)
	return got, err
}

func (c *APIClient) GetPlan(telegramID int64, id uuid.UUID) (plan.Plan, error) {
	body := struct {
		ID uuid.UUID `json:"id"`
	}{id}
	var got plan.Plan
	err := c.request(telegramID, http.MethodGet, "/api/plan/", body, &got)
	return got, err
}

func (c *APIClient) CreatePlan(
	telegramID int64,
	name string,
	description *string,
	devices int,
	traffic *int,
	days int,
	active bool,
) (uuid.UUID, error) {
	return c.createPlan("/api/plan/", telegramID, name, description, devices, traffic, days, active)
}

func (c *APIClient) CreateTrial(telegramID int64, name string, description *string, devices int, traffic *int, days int) (uuid.UUID, error) {
	return c.createPlan("/api/plan/trial", telegramID, name, description, devices, traffic, days, false)
}

func (c *APIClient) createPlan(path string, telegramID int64, name string, description *string, devices int, traffic *int, days int, active bool) (uuid.UUID, error) {
	body := struct {
		Name        string  `json:"name"`
		Description *string `json:"description"`
		Devices     int     `json:"devices_supported"`
		Traffic     *int    `json:"traffic_limit_gb"`
		Days        int     `json:"duration_days"`
		Active      bool    `json:"is_active"`
	}{name, description, devices, traffic, days, active}
	var got struct {
		ID uuid.UUID `json:"id"`
	}
	err := c.request(telegramID, http.MethodPost, path, body, &got)
	return got.ID, err
}

func (c *APIClient) ChangePlanName(telegramID int64, id uuid.UUID, value string) error {
	body := struct {
		ID    uuid.UUID `json:"id"`
		Value string    `json:"new_name"`
	}{id, value}
	return c.request(telegramID, http.MethodPatch, "/api/plan/name", body, nil)
}

func (c *APIClient) ChangePlanDescription(telegramID int64, id uuid.UUID, value *string) error {
	body := struct {
		ID    uuid.UUID `json:"id"`
		Value *string   `json:"new_description"`
	}{id, value}
	return c.request(telegramID, http.MethodPatch, "/api/plan/description", body, nil)
}

func (c *APIClient) ChangePlanDevices(telegramID int64, id uuid.UUID, value int) error {
	body := struct {
		ID    uuid.UUID `json:"id"`
		Value int       `json:"new_devices_supported"`
	}{id, value}
	return c.request(telegramID, http.MethodPatch, "/api/plan/devices", body, nil)
}

func (c *APIClient) ChangePlanTraffic(telegramID int64, id uuid.UUID, value *int) error {
	body := struct {
		ID    uuid.UUID `json:"id"`
		Value *int      `json:"new_traffic_limit_gb"`
	}{id, value}
	return c.request(telegramID, http.MethodPatch, "/api/plan/traffic", body, nil)
}

func (c *APIClient) ChangePlanDuration(telegramID int64, id uuid.UUID, value int) error {
	body := struct {
		ID    uuid.UUID `json:"id"`
		Value int       `json:"new_duration_days"`
	}{id, value}
	return c.request(telegramID, http.MethodPatch, "/api/plan/duration", body, nil)
}

func (c *APIClient) ChangePlanActive(telegramID int64, id uuid.UUID, value bool) error {
	body := struct {
		ID    uuid.UUID `json:"id"`
		Value bool      `json:"is_active"`
	}{id, value}
	return c.request(telegramID, http.MethodPatch, "/api/plan/active", body, nil)
}

func (c *APIClient) DeletePlan(telegramID int64, id uuid.UUID) error {
	body := struct {
		ID uuid.UUID `json:"id"`
	}{id}
	return c.request(telegramID, http.MethodDelete, "/api/plan/", body, nil)
}

func (c *APIClient) GetPaymentProvider(telegramID int64, id uuid.UUID) (payment_provider.PaymentProvider, error) {
	body := struct {
		ID uuid.UUID `json:"id"`
	}{id}
	var got payment_provider.PaymentProvider
	err := c.request(telegramID, http.MethodGet, "/api/payment-provider/", body, &got)
	return got, err
}

func (c *APIClient) CreatePaymentProvider(
	telegramID int64,
	code string,
	name string,
	active bool,
) (uuid.UUID, error) {
	body := struct {
		Code   string `json:"code"`
		Name   string `json:"name"`
		Active bool   `json:"is_active"`
	}{code, name, active}
	var got struct {
		ID uuid.UUID `json:"id"`
	}
	err := c.request(telegramID, http.MethodPost, "/api/payment-provider/", body, &got)
	return got.ID, err
}

func (c *APIClient) ChangePaymentProviderName(telegramID int64, code string, name string) error {
	body := struct {
		Code string `json:"code"`
		Name string `json:"new_name"`
	}{code, name}
	return c.request(telegramID, http.MethodPatch, "/api/payment-provider/name", body, nil)
}

func (c *APIClient) ChangePaymentProviderActive(telegramID int64, code string, active bool) error {
	body := struct {
		Code   string `json:"code"`
		Active bool   `json:"is_active"`
	}{code, active}
	return c.request(telegramID, http.MethodPatch, "/api/payment-provider/active", body, nil)
}

func (c *APIClient) DeletePaymentProvider(telegramID int64, code string) error {
	body := struct {
		Code string `json:"code"`
	}{code}
	return c.request(telegramID, http.MethodDelete, "/api/payment-provider/", body, nil)
}

func (c *APIClient) GetPlanPaymentProviders(telegramID int64, planID uuid.UUID) ([]plan_payment_provider.PlanPaymentProvider, error) {
	body := struct {
		PlanID uuid.UUID `json:"plan_id"`
	}{planID}
	var got []plan_payment_provider.PlanPaymentProvider
	err := c.request(telegramID, http.MethodGet, "/api/plan-payment-provider/plan", body, &got)
	return got, err
}

func (c *APIClient) GetPlanPaymentProvider(telegramID int64, id uuid.UUID) (plan_payment_provider.PlanPaymentProvider, error) {
	body := struct {
		ID uuid.UUID `json:"id"`
	}{id}
	var got plan_payment_provider.PlanPaymentProvider
	err := c.request(telegramID, http.MethodGet, "/api/plan-payment-provider/", body, &got)
	return got, err
}

func (c *APIClient) CreatePlanPaymentProvider(
	telegramID int64,
	planID uuid.UUID,
	providerID uuid.UUID,
	price decimal.Decimal,
	currency string,
	active bool,
) (uuid.UUID, error) {
	body := struct {
		PlanID     uuid.UUID       `json:"plan_id"`
		ProviderID uuid.UUID       `json:"payment_provider_id"`
		Price      decimal.Decimal `json:"price"`
		Currency   string          `json:"currency"`
		Active     bool            `json:"is_active"`
	}{planID, providerID, price, currency, active}
	var got struct {
		ID uuid.UUID `json:"id"`
	}
	err := c.request(telegramID, http.MethodPost, "/api/plan-payment-provider/", body, &got)
	return got.ID, err
}

func (c *APIClient) ChangePrice(telegramID int64, id uuid.UUID, price decimal.Decimal) error {
	body := struct {
		ID    uuid.UUID       `json:"id"`
		Price decimal.Decimal `json:"new_price"`
	}{id, price}
	return c.request(telegramID, http.MethodPatch, "/api/plan-payment-provider/price", body, nil)
}

func (c *APIClient) ChangeCurrency(telegramID int64, id uuid.UUID, currency string) error {
	body := struct {
		ID       uuid.UUID `json:"id"`
		Currency string    `json:"new_currency"`
	}{id, currency}
	return c.request(telegramID, http.MethodPatch, "/api/plan-payment-provider/currency", body, nil)
}

func (c *APIClient) ChangePlanPaymentProviderActive(telegramID int64, id uuid.UUID, active bool) error {
	body := struct {
		ID     uuid.UUID `json:"id"`
		Active bool      `json:"is_active"`
	}{id, active}
	return c.request(telegramID, http.MethodPatch, "/api/plan-payment-provider/active", body, nil)
}

func (c *APIClient) DeletePlanPaymentProvider(telegramID int64, id uuid.UUID) error {
	body := struct {
		ID uuid.UUID `json:"id"`
	}{id}
	return c.request(telegramID, http.MethodDelete, "/api/plan-payment-provider/", body, nil)
}

func (c *APIClient) CreateNotification(
	telegramID int64,
	userIDs []uuid.UUID,
	kind notification.NotificationType,
	message string,
	sendAt time.Time,
) (uuid.UUID, error) {
	body := struct {
		UserIDs []uuid.UUID                   `json:"user_ids"`
		Kind    notification.NotificationType `json:"type"`
		Message string                        `json:"message"`
		SendAt  time.Time                     `json:"send_at"`
	}{userIDs, kind, message, sendAt}
	var got struct {
		ID uuid.UUID `json:"id"`
	}
	err := c.request(telegramID, http.MethodPost, "/api/notification/", body, &got)
	return got.ID, err
}

func (c *APIClient) GetNotification(telegramID int64, id uuid.UUID) (notification.Notification, error) {
	body := struct {
		ID uuid.UUID `json:"id"`
	}{id}
	var got notification.Notification
	err := c.request(telegramID, http.MethodGet, "/api/notification/", body, &got)
	return got, err
}

func (c *APIClient) GetUnsent(telegramID int64) ([]notification.Notification, error) {

	var got []notification.Notification
	err := c.request(telegramID, http.MethodGet, "/api/notification/unsent", nil, &got)
	return got, err
}

type ResponseError struct {
	StatusCode int
}

func (e ResponseError) Error() string { return fmt.Sprintf("admin bot: HTTP %d", e.StatusCode) }

func (c *APIClient) request(telegramID int64, method, path string, body, result any) error {
	var data []byte
	var err error
	if body != nil {
		data, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	req, err := http.NewRequest(method, c.baseURL+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("X-Telegram-ID", strconv.FormatInt(telegramID, 10))
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ResponseError{StatusCode: resp.StatusCode}
	}
	if result == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(result)
}
