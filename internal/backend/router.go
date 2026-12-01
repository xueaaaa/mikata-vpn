package backend

import (
	"github.com/go-chi/chi/v5"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/order"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/payment_method"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan_payment_method"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/user"
	"github.com/xueaaaa/mikata-vpn/internal/backend/middleware"
	user2 "github.com/xueaaaa/mikata-vpn/internal/service/user"
)

func NewRouter(
	user user.UserHandler,
	userService user2.UserService,
	pp payment_provider.PaymentProviderHandler,
	pm payment_method.PaymentMethodHandler,
	plan plan.PlanHandler,
	ppm plan_payment_method.PlanPaymentMethodHandler,
	order order.OrderHandler,
) chi.Router {
	r := chi.NewRouter()

	r.Route("/api", func(r chi.Router) {
		r.Route("/user", func(r chi.Router) {
			r.Post("/", user.Create)

			r.Group(func(r chi.Router) {
				r.Use(middleware.Authenticate(userService))

				r.Get("/", user.Get)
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

		r.Route("/payment-method", func(r chi.Router) {
			r.Use(middleware.Authenticate(userService))

			r.Get("/", pm.Get)

			r.Group(func(r chi.Router) {
				r.Use(middleware.Authorize(user2.Admin))

				r.Post("/", pm.Create)
				r.Patch("/name", pm.ChangeName)
				r.Patch("/active", pm.ChangeActive)
				r.Delete("/", pm.Delete)
			})
		})

		r.Route("/plan", func(r chi.Router) {
			r.Use(middleware.Authenticate(userService))

			r.Get("/", plan.Get)
			r.Get("/all", plan.GetAll)

			r.Group(func(r chi.Router) {
				r.Use(middleware.Authorize(user2.Admin))

				r.Post("/", plan.Create)
				r.Patch("/name", plan.ChangeName)
				r.Patch("/description", plan.ChangeDescription)
				r.Patch("/devices", plan.ChangeDevicesSupported)
				r.Patch("/traffic", plan.ChangeTrafficLimit)
				r.Patch("/duration", plan.ChangeDuration)
				r.Patch("/active", plan.ChangeActive)
				r.Delete("/", plan.Delete)
			})
		})

		r.Route("/plan-payment-method", func(r chi.Router) {
			r.Use(middleware.Authenticate(userService))

			r.Get("/", ppm.Get)
			r.Get("/plan", ppm.GetForPlan)

			r.Group(func(r chi.Router) {
				r.Use(middleware.Authorize(user2.Admin))

				r.Post("/", ppm.Create)
				r.Patch("/price", ppm.ChangePrice)
				r.Patch("/currency", ppm.ChangeCurrency)
				r.Patch("/active", ppm.ChangeActive)
				r.Delete("/", ppm.Delete)
			})
		})

		r.Route("/order", func(r chi.Router) {
			r.Use(middleware.Authenticate(userService))

			r.Post("/", order.Create)
		})
	})

	return r
}
