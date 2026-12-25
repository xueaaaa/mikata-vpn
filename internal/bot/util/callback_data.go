package util

type CallbackDataPrefix string

const (
	ViewPlan         CallbackDataPrefix = "view_plan:"      // + planID
	CreateOrder      CallbackDataPrefix = "create_order:"   // + planPaymentProviderID
	CreatePayment    CallbackDataPrefix = "create_payment:" // + orderID
	CheckPayment     CallbackDataPrefix = "check_payment:"  // + orderID
	ViewSubscription CallbackDataPrefix = "view_sub:"       // + subscriptionID
)
