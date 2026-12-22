package util

type CallbackDataPrefix string

const (
	ViewPlan      CallbackDataPrefix = "view_plan:"      // + planID
	CreateOrder   CallbackDataPrefix = "create_order:"   // + planPaymentProviderID
	CreatePayment CallbackDataPrefix = "create_payment:" // + orderID
)
