package util

type CallbackDataPrefix string

const (
	Plan         CallbackDataPrefix = "plan:"
	Provider     CallbackDataPrefix = "provider:"
	Price        CallbackDataPrefix = "price:"
	User         CallbackDataPrefix = "user:"
	Notification CallbackDataPrefix = "notification:"
)
