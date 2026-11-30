package middleware

import (
	"context"
	errors2 "errors"
	"net/http"
	"strconv"

	"github.com/xueaaaa/mikata-vpn/internal/errors"
	repository "github.com/xueaaaa/mikata-vpn/internal/repository/user"
)

type userContextKey struct{}

func Authenticate(repo repository.UserRepository) func(handler http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			telegramID, err := strconv.ParseInt(r.Header.Get("X-Telegram-ID"), 10, 64)

			if err != nil {
				http.Error(w, "", http.StatusUnauthorized)
				return
			}

			usr, err := repo.Get(r.Context(), telegramID)
			if err != nil {
				if errors2.Is(err, errors.ErrUserNotFound) {
					http.Error(w, "", http.StatusUnauthorized)
					return
				}

				http.Error(w, "", http.StatusInternalServerError)
				return
			}

			if usr.Blocked {
				http.Error(w, "", http.StatusForbidden)
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey{}, usr)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
