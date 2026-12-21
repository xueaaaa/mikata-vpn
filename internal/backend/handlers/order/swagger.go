package order

// MockWebhookRequest documents the JSON payload accepted by the mock gateway.
type MockWebhookRequest struct {
	PaymentID string `json:"payment_id"`
	Status    string `json:"status"`
	Amount    string `json:"amount"`
	Currency  string `json:"currency"`
}
