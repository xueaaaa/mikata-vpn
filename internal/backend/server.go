package backend

import (
	"context"
	"net/http"
	"time"

	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/order"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/payment_method"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan_payment_method"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/user"
	user2 "github.com/xueaaaa/mikata-vpn/internal/service/user"
)

type Server struct {
	server *http.Server
}

func NewServer(
	addr string,
	user user.UserHandler,
	userService user2.UserService,
	pp payment_provider.PaymentProviderHandler,
	pm payment_method.PaymentMethodHandler,
	plan plan.PlanHandler,
	ppm plan_payment_method.PlanPaymentMethodHandler,
	order order.OrderHandler,
	readHeaderTimeout time.Duration,
	readTimeout time.Duration,
	writeTimeout time.Duration,
	idleTimeout time.Duration,
) *Server {
	router := NewRouter(
		user,
		userService,
		pp,
		pm,
		plan,
		ppm,
		order,
	)

	return &Server{
		server: &http.Server{
			Addr:              addr,
			Handler:           router,
			ReadHeaderTimeout: readHeaderTimeout,
			ReadTimeout:       readTimeout,
			WriteTimeout:      writeTimeout,
			IdleTimeout:       idleTimeout,
		},
	}
}

func (s *Server) Run() error {
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
