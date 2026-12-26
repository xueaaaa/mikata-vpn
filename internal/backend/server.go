package backend

import (
	"context"
	"net/http"
	"time"

	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/notification"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/order"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/plan_payment_provider"
	"github.com/xueaaaa/mikata-vpn/internal/backend/handlers/subscription"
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
	plan plan.PlanHandler,
	ppp plan_payment_provider.PlanPaymentProviderHandler,
	order order.OrderHandler,
	subscription subscription.SubscriptionHandler,
	notification notification.NotificationHandler,
	readHeaderTimeout time.Duration,
	readTimeout time.Duration,
	writeTimeout time.Duration,
	idleTimeout time.Duration,
) *Server {
	router := NewRouter(
		user,
		userService,
		pp,
		plan,
		ppp,
		order,
		subscription,
		notification,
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
