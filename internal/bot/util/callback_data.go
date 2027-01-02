package util

type CallbackDataPrefix string

const (
	CheckSubscription  CallbackDataPrefix = "check_subscription"
	ActivateTrial      CallbackDataPrefix = "activate_trial"
	ViewPlan           CallbackDataPrefix = "view_plan:"      // + planID
	CreateOrder        CallbackDataPrefix = "create_order:"   // + planPaymentProviderID
	CreatePayment      CallbackDataPrefix = "create_payment:" // + orderID
	CheckPayment       CallbackDataPrefix = "check_payment:"  // + orderID
	ViewSubscription   CallbackDataPrefix = "view_sub:"       // + subscriptionID
	RenewSubscription  CallbackDataPrefix = "renew_sub:"      // + subscriptionID
	CreateRenewalOrder CallbackDataPrefix = "renew_order:"    // + base64(subscriptionID + paymentProviderID)
)
