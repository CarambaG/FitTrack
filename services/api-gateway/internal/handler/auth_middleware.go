package handler

import (
	"net/http"
	"strconv"
	"strings"

	"fittrack/pkg/httpx"
	fitjwt "fittrack/pkg/jwt"
	"fittrack/pkg/middleware"
	"fittrack/services/api-gateway/internal/service"
)

func GRPCAuth(authClient *service.AuthClient) middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				httpx.Error(w, http.StatusUnauthorized, "missing bearer token")
				return
			}

			token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
			res, err := authClient.ValidateToken(r.Context(), token)
			if err != nil || !res.Valid {
				httpx.Error(w, http.StatusUnauthorized, "invalid token")
				return
			}

			r.Header.Set("X-User-ID", strconv.FormatInt(res.User.UserID, 10))
			r.Header.Set("X-User-Role", res.User.Role)
			next.ServeHTTP(w, r.WithContext(fitjwt.WithUser(r.Context(), res.User.UserID, res.User.Role)))
		})
	}
}
