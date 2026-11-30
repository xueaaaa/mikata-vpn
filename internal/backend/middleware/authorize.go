package middleware

import (
	"net/http"

	"github.com/xueaaaa/mikata-vpn/internal/service/user"
)

func Authorize(required user.AccessLevel) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			usr, ok := GetUser(r.Context())
			if !ok {
				http.Error(w, "", http.StatusUnauthorized)
				return
			}

			if usr.AccessLevel < required {
				http.Error(w, "", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
