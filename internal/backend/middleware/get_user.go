package middleware

import (
	"context"

	"github.com/xueaaaa/mikata-vpn/internal/service/user"
)

func GetUser(ctx context.Context) (*user.User, bool) {
	usr, ok := ctx.Value(userContextKey{}).(*user.User)
	return usr, ok
}
