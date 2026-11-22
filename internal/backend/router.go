package backend

import (
	"github.com/go-chi/chi/v5"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/user"
)

func NewRouter(
	user user.UserHandler,
) chi.Router {
	r := chi.NewRouter()

	r.Route("/api", func(r chi.Router) {
		r.Route("/user", func(r chi.Router) {
			r.Post("/", user.Create)
			r.Get("/", user.Get)
			r.Patch("/username", user.ChangeUsername)
			r.Patch("/block", user.Block)
		})
	})

	return r
}
