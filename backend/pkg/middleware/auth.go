package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	appjwt "github.com/2431-messenger/backend/pkg/jwt"
	"github.com/2431-messenger/backend/pkg/response"
)

type contextKey string

const (
	userIDKey   contextKey = "user_id"
	deviceIDKey contextKey = "device_id"
)

func Auth(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.Error(w, http.StatusUnauthorized, response.ErrUnauthorized, "missing authorization header")
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
				response.Error(w, http.StatusUnauthorized, response.ErrUnauthorized, "malformed authorization header")
				return
			}

			claims, err := appjwt.ValidateToken(jwtSecret, parts[1])
			if err != nil {
				response.Error(w, http.StatusUnauthorized, response.ErrUnauthorized, "invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, claims.UserID)
			ctx = context.WithValue(ctx, deviceIDKey, claims.DeviceID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserIDFromContext(ctx context.Context) uuid.UUID {
	id, _ := ctx.Value(userIDKey).(uuid.UUID)
	return id
}

func DeviceIDFromContext(ctx context.Context) uuid.UUID {
	id, _ := ctx.Value(deviceIDKey).(uuid.UUID)
	return id
}
