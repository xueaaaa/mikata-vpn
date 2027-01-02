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
	errors2 "github.com/xueaaaa/mikata-vpn/internal/errors"
	"github.com/xueaaaa/mikata-vpn/internal/service/notification"
	"github.com/xueaaaa/mikata-vpn/internal/service/order"
	"github.com/xueaaaa/mikata-vpn/internal/service/payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/service/plan"
	"github.com/xueaaaa/mikata-vpn/internal/service/plan_payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/service/subscription"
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

func (c *APIClient) UserUsedTrial(telegramID int64) (bool, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/user/used-trial", nil)
	if err != nil {
		return true, err
	}
	c.interceptUserTelegramID(req, telegramID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return true, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return true, c.handleError(resp)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return true, err
	}

	var got struct {
		Used bool `json:"used"`
	}
	err = json.Unmarshal(data, &got)
	if err != nil {
		return true, err
	}

	return got.Used, nil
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

func (c *APIClient) GetTrialPlan(telegramID int64) (plan.Plan, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/plan/trial", nil)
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

	var p plan.Plan
	err = json.Unmarshal(data, &p)
	if err != nil {
		return plan.Plan{}, err
	}

	return p, nil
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

func (c *APIClient) GetPlanPaymentProvider(telegramID int64, id uuid.UUID) (plan_payment_provider.PlanPaymentProvider, error) {
	var ppp plan_payment_provider.PlanPaymentProvider
	body, err := json.Marshal(struct {
		ID uuid.UUID `json:"id"`
	}{id})
	if err != nil {
		return ppp, err
	}

	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/plan-payment-provider", bytes.NewBuffer(body))
	if err != nil {
		return ppp, err
	}
	c.interceptUserTelegramID(req, telegramID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return ppp, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ppp, c.handleError(resp)
	}

	err = json.NewDecoder(resp.Body).Decode(&ppp)
	return ppp, err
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

func (c *APIClient) CreateOrder(
	telegramID int64,
	paymentProviderID uuid.UUID,
	planID uuid.UUID,
) (uuid.UUID, error) {
	body := struct {
		PaymentProviderID uuid.UUID `json:"payment_provider_id"`
		PlanID            uuid.UUID `json:"plan_id"`
	}{paymentProviderID, planID}
	bodyJson, err := json.Marshal(body)
	if err != nil {
		return uuid.Nil(), err
	}

	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/api/order/", bytes.NewBuffer(bodyJson))
	if err != nil {
		return uuid.Nil(), err
	}
	c.interceptUserTelegramID(req, telegramID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return uuid.Nil(), err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return uuid.Nil(), c.handleError(resp)
	}

	var result struct {
		ID uuid.UUID `json:"id"`
	}
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return uuid.Nil(), err
	}

	return result.ID, nil
}

func (c *APIClient) GetOrder(telegramID int64, orderID uuid.UUID) (order.Order, error) {
	body := struct {
		ID uuid.UUID `json:"id"`
	}{ID: orderID}
	bodyJson, err := json.Marshal(body)
	if err != nil {
		return order.Order{}, err
	}

	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/order/", bytes.NewBuffer(bodyJson))
	if err != nil {
		return order.Order{}, err
	}
	c.interceptUserTelegramID(req, telegramID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return order.Order{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return order.Order{}, c.handleError(resp)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return order.Order{}, err
	}

	var got order.Order
	err = json.Unmarshal(data, &got)
	if err != nil {
		return order.Order{}, err
	}

	return got, nil
}

func (c *APIClient) CreatePayment(telegramID int64, orderID uuid.UUID) (string, error) {
	body := struct {
		OrderID uuid.UUID `json:"order_id"`
	}{orderID}
	bodyJson, err := json.Marshal(body)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/api/order/pay", bytes.NewBuffer(bodyJson))
	if err != nil {
		return "", err
	}
	c.interceptUserTelegramID(req, telegramID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return "", c.handleError(resp)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	respData := struct {
		InternalPaymentID uuid.UUID `json:"internal_payment_id"`
		PaymentURL        string    `json:"payment_url"`
	}{}
	err = json.Unmarshal(data, &respData)
	if err != nil {
		return "", err
	}

	return respData.PaymentURL, err
}

func (c *APIClient) GetSubscription(telegramID int64, subscriptionID uuid.UUID) (subscription.Subscription, error) {
	body := struct {
		ID uuid.UUID `json:"id"`
	}{subscriptionID}
	bodyJson, err := json.Marshal(body)
	if err != nil {
		return subscription.Subscription{}, err
	}

	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/subscription", bytes.NewBuffer(bodyJson))
	if err != nil {
		return subscription.Subscription{}, err
	}
	c.interceptUserTelegramID(req, telegramID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return subscription.Subscription{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return subscription.Subscription{}, c.handleError(resp)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return subscription.Subscription{}, err
	}

	var sub subscription.Subscription
	err = json.Unmarshal(data, &sub)
	if err != nil {
		return subscription.Subscription{}, err
	}

	return sub, nil
}

func (c *APIClient) GetAllSubscriptions(telegramID int64) ([]subscription.Subscription, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/subscription/all", nil)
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

	var subs []subscription.Subscription
	err = json.Unmarshal(data, &subs)
	if err != nil {
		return nil, err
	}

	return subs, nil
}

func (c *APIClient) GetSubscriptionByOrder(telegramID int64, orderID uuid.UUID) (subscription.Subscription, error) {
	body := struct {
		OrderID uuid.UUID `json:"order_id"`
	}{orderID}
	bodyJson, err := json.Marshal(body)
	if err != nil {
		return subscription.Subscription{}, err
	}

	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/subscription/order", bytes.NewBuffer(bodyJson))
	if err != nil {
		return subscription.Subscription{}, err
	}
	c.interceptUserTelegramID(req, telegramID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return subscription.Subscription{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return subscription.Subscription{}, c.handleError(resp)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return subscription.Subscription{}, err
	}

	var sub subscription.Subscription
	err = json.Unmarshal(data, &sub)
	if err != nil {
		return subscription.Subscription{}, err
	}

	return sub, err
}

func (c *APIClient) CreateRenewalOrder(
	telegramID int64,
	subscriptionID uuid.UUID,
	paymentProviderID uuid.UUID,
) (uuid.UUID, error) {
	body := struct {
		ID                uuid.UUID `json:"id"`
		PaymentProviderID uuid.UUID `json:"payment_provider_id"`
	}{subscriptionID, paymentProviderID}
	bodyJson, err := json.Marshal(body)
	if err != nil {
		return uuid.Nil(), err
	}

	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/api/subscription/renew", bytes.NewBuffer(bodyJson))
	if err != nil {
		return uuid.Nil(), err
	}
	c.interceptUserTelegramID(req, telegramID)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return uuid.Nil(), err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return uuid.Nil(), c.handleError(resp)
	}

	var result struct {
		OrderID uuid.UUID `json:"order_id"`
	}
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return uuid.Nil(), err
	}

	return result.OrderID, nil
}

func (c *APIClient) CreateTrial(telegramID int64) (uuid.UUID, error) {
	req, err := http.NewRequest(http.MethodPost, c.baseURL+"/api/subscription/trial", nil)
	if err != nil {
		return uuid.Nil(), err
	}
	c.interceptUserTelegramID(req, telegramID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return uuid.Nil(), err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return uuid.Nil(), c.handleError(resp)
	}

	var result struct {
		ID uuid.UUID `json:"id"`
	}
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return uuid.Nil(), err
	}

	return result.ID, nil
}

func (c *APIClient) GetUnsent(telegramID int64) ([]notification.Notification, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+"/api/notification/unsent", nil)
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

	var notifications []notification.Notification
	err = json.Unmarshal(data, &notifications)
	if err != nil {
		return nil, err
	}

	return notifications, nil
}

func (c *APIClient) MarkSent(
	telegramID int64,
	notificationID uuid.UUID,
	userID uuid.UUID,
) error {
	body := struct {
		NotificationID uuid.UUID `json:"notification_id"`
		UserID         uuid.UUID `json:"user_id"`
	}{notificationID, userID}
	bodyJson, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPatch, c.baseURL+"/api/notification/sent", bytes.NewBuffer(bodyJson))
	if err != nil {
		return err
	}
	c.interceptUserTelegramID(req, telegramID)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return c.handleError(resp)
	}

	return nil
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
