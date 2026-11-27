package backend

import (
	"github.com/go-chi/chi/v5"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/user"
)

func NewRouter(
	user user.UserHandler,
	pp payment_provider.PaymentProviderHandler,
) chi.Router {
	r := chi.NewRouter()

	r.Route("/api", func(r chi.Router) {
		r.Route("/user", func(r chi.Router) {
			r.Post("/", user.Create)
			r.Get("/", user.Get)
			r.Patch("/username", user.ChangeUsername)
			r.Patch("/block", user.Block)
			r.Delete("/", user.Delete)
		})

		r.Route("/payment-provider", func(r chi.Router) {
			r.Post("/", pp.Create)
			r.Get("/", pp.Get)
			r.Patch("/name", pp.ChangeName)
			r.Patch("/active", pp.ChangeActive)
			r.Delete("/", pp.Delete)
		})
	})

	return r
}
