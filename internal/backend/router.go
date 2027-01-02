package backend

import (
	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger/v2"
	_ "github.com/xueaaaa/mikata-vpn/docs"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/notification"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/order"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan_payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/subscription"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/user"
	"github.com/xueaaaa/mikata-vpn/internal/backend/middleware"
	user2 "github.com/xueaaaa/mikata-vpn/internal/service/user"
)

func NewRouter(
	user user.UserHandler,
	userService user2.UserService,
	pp payment_provider.PaymentProviderHandler,
	plan plan.PlanHandler,
	ppp plan_payment_provider.PlanPaymentProviderHandler,
	order order.OrderHandler,
	subscription subscription.SubscriptionHandler,
	notification notification.NotificationHandler,
) chi.Router {
	r := chi.NewRouter()

	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	r.Route("/api", func(r chi.Router) {
		r.Route("/user", func(r chi.Router) {
			r.Post("/", user.Create)

			r.Group(func(r chi.Router) {
				r.Use(middleware.Authenticate(userService))

				r.Get("/", user.Get)
				r.Get("/used-trial", user.UsedTrial)
				r.Patch("/username", user.ChangeUsername)
				r.Patch("/block", user.Block)
				r.Delete("/", user.Delete)
			})
		})

		r.Route("/payment-provider", func(r chi.Router) {
			r.Use(middleware.Authenticate(userService))

			r.Get("/", pp.Get)

			r.Group(func(r chi.Router) {
				r.Use(middleware.Authorize(user2.Admin))

				r.Post("/", pp.Create)
				r.Patch("/name", pp.ChangeName)
				r.Patch("/active", pp.ChangeActive)
				r.Delete("/", pp.Delete)
			})
		})

		r.Route("/plan", func(r chi.Router) {
			r.Use(middleware.Authenticate(userService))

			r.Get("/", plan.Get)
			r.Get("/all", plan.GetAll)
			r.Get("/trial", plan.GetTrial)

			r.Group(func(r chi.Router) {
				r.Use(middleware.Authorize(user2.Admin))

				r.Post("/", plan.Create)
				r.Post("/trial", plan.CreateTrial)
				r.Get("/trial/all", plan.GetAllTrials)
				r.Patch("/name", plan.ChangeName)
				r.Patch("/description", plan.ChangeDescription)
				r.Patch("/devices", plan.ChangeDevicesSupported)
				r.Patch("/traffic", plan.ChangeTrafficLimit)
				r.Patch("/duration", plan.ChangeDuration)
				r.Patch("/active", plan.ChangeActive)
				r.Delete("/", plan.Delete)
			})
		})

		r.Route("/plan-payment-provider", func(r chi.Router) {
			r.Use(middleware.Authenticate(userService))

			r.Get("/", ppp.Get)
			r.Get("/plan", ppp.GetForPlan)

			r.Group(func(r chi.Router) {
				r.Use(middleware.Authorize(user2.Admin))

				r.Post("/", ppp.Create)
				r.Patch("/price", ppp.ChangePrice)
				r.Patch("/currency", ppp.ChangeCurrency)
				r.Patch("/active", ppp.ChangeActive)
				r.Delete("/", ppp.Delete)
			})
		})

		r.Route("/order", func(r chi.Router) {
			r.Use(middleware.Authenticate(userService))

			r.Post("/", order.Create)
			r.Post("/pay", order.Pay)
			r.Get("/", order.Get)
		})

		r.Route("/subscription", func(r chi.Router) {
			r.Use(middleware.Authenticate(userService))

			r.Post("/trial", subscription.Trial)
			r.Get("/", subscription.Get)
			r.Get("/all", subscription.GetForUser)
			r.Get("/order", subscription.GetByOrder)
			r.Post("/renew", subscription.Renew)
		})

		r.Route("/notification", func(r chi.Router) {
			r.Use(middleware.Authenticate(userService))
			r.Use(middleware.Authorize(user2.Admin))

			r.Post("/", notification.Create)
			r.Get("/", notification.Get)
			r.Get("/unsent", notification.GetUnsent)
			r.Patch("/sent", notification.MarkSent)
		})

		r.Post("/webhooks/payments/{provider}", order.HandleWebhook)
	})

	return r
}
