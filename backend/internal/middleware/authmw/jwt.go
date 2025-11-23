package authmw

import (
	"context"
	"net/http"
	"strings"

	appauth "github.com/your-org/pinayconnect/backend/internal/auth"
)

type ctxKey string

const (
	ContextUserIDKey ctxKey = "userID"
)

// JWT validates a bearer token and injects user ID into context.
func JWT(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			tokenString := strings.TrimPrefix(auth, "Bearer ")

			userID, err := appauth.ParseToken(tokenString, secret)
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), ContextUserIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// AdminOnly gate for admin-only endpoints. Replace with proper role check.
func AdminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// TODO: check user claims/role from context or DB
		next.ServeHTTP(w, r)
	})
}

// UserIDFromContext fetches the authenticated user ID from context.
func UserIDFromContext(r *http.Request) (int64, bool) {
	val := r.Context().Value(ContextUserIDKey)
	id, ok := val.(int64)
	return id, ok
}
